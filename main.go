package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const version = "0.2.0"

// ── ANSI ─────────────────────────────────────────────────────────
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	white  = "\033[97m"
)

// ── Data types ────────────────────────────────────────────────────
type message struct {
	Model string `json:"model"`
	Usage struct {
		InputTokens              int64 `json:"input_tokens"`
		OutputTokens             int64 `json:"output_tokens"`
		CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

type entry struct {
	Timestamp string  `json:"timestamp"`
	Message   message `json:"message"`
	CostUSD   float64 `json:"costUSD"`
}

type modelStat struct {
	input    int64
	output   int64
	cacheR   int64
	cacheW   int64
	messages int64
}

type dayKey struct {
	date  string
	model string
}

// ── Helpers ───────────────────────────────────────────────────────
func commas(n int64) string {
	if n == 0 {
		return "0"
	}
	s := fmt.Sprintf("%d", n)
	out := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += ","
		}
		out += string(c)
	}
	return out
}

func shortM(m string) string {
	s := strings.TrimPrefix(m, "claude-")
	// truncate at 24 chars
	if len(s) > 24 {
		s = s[:24]
	}
	return s
}

func bar(val, max int64, width int) string {
	if max == 0 {
		return strings.Repeat("░", width)
	}
	filled := int(math.Round(float64(val) / float64(max) * float64(width)))
	if filled > width {
		filled = width
	}
	pct := float64(val) / float64(max) * 100
	color := green
	if pct > 70 {
		color = yellow
	}
	return color + strings.Repeat("█", filled) + dim + strings.Repeat("░", width-filled) + reset
}

func section(title, sub string) {
	fmt.Printf("\n%s%s%s  %s%s%s\n", bold, title, reset, dim, sub, reset)
	fmt.Println(strings.Repeat("━", 54))
}

// ── Scanner ───────────────────────────────────────────────────────
func scan(claudeDir string, since time.Time) (
	allStats map[string]*modelStat,
	dayStats map[dayKey]*modelStat,
	totalCost float64,
	fileCount int,
) {
	allStats = map[string]*modelStat{}
	dayStats = map[dayKey]*modelStat{}

	root := filepath.Join(claudeDir, "projects")
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		fileCount++
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 4*1024*1024), 4*1024*1024)
		for sc.Scan() {
			var e entry
			if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
				continue
			}
			totalCost += e.CostUSD

			u := e.Message.Usage
			if e.Message.Model == "" || (u.InputTokens == 0 && u.OutputTokens == 0) {
				continue
			}

			// Parse timestamp (ISO string "2026-05-22T..." or 0)
			var ts time.Time
			if e.Timestamp != "" {
				ts, _ = time.Parse(time.RFC3339, e.Timestamp)
				if ts.IsZero() {
					// Try without nanoseconds
					ts, _ = time.Parse("2006-01-02T15:04:05.999Z", e.Timestamp)
				}
			}

			// All-time
			if allStats[e.Message.Model] == nil {
				allStats[e.Message.Model] = &modelStat{}
			}
			s := allStats[e.Message.Model]
			s.input += u.InputTokens
			s.output += u.OutputTokens
			s.cacheR += u.CacheReadInputTokens
			s.cacheW += u.CacheCreationInputTokens
			s.messages++

			// Per-day (only if within window)
			if !ts.IsZero() && !ts.Before(since) {
				date := ts.UTC().Format("2006-01-02")
				k := dayKey{date: date, model: e.Message.Model}
				if dayStats[k] == nil {
					dayStats[k] = &modelStat{}
				}
				ds := dayStats[k]
				ds.input += u.InputTokens
				ds.output += u.OutputTokens
				ds.messages++
			}
		}
		return nil
	})
	return
}

// ── Main ──────────────────────────────────────────────────────────
func main() {
	days := flag.Int("days", 7, "Days of history to show in the daily chart")
	flag.Parse()

	claudeDir := filepath.Join(os.Getenv("HOME"), ".claude")

	// Header
	fmt.Printf("\n%s╔══════════════════════════════════════════════╗%s\n", cyan, reset)
	fmt.Printf("%s║%s  %sclaude-report%s v%s  ·  %s%-21s%s  %s║%s\n",
		cyan, reset, bold, reset, version, dim, time.Now().Format("2006-01-02 15:04"), reset, cyan, reset)
	fmt.Printf("%s╚══════════════════════════════════════════════╝%s\n", cyan, reset)

	since := time.Now().UTC().AddDate(0, 0, -*days)
	allStats, dayStats, totalCost, fileCount := scan(claudeDir, since)

	if len(allStats) == 0 {
		fmt.Printf("\n%sNo usage data found in %s/projects/%s\n\n", yellow, claudeDir, reset)
		os.Exit(1)
	}

	// ── Today ─────────────────────────────────────────────────────
	today := time.Now().UTC().Format("2006-01-02")
	var todayModels []string
	todayTotals := map[string]*modelStat{}
	for k, s := range dayStats {
		if k.date == today {
			todayModels = append(todayModels, k.model)
			todayTotals[k.model] = s
		}
	}
	sort.Slice(todayModels, func(i, j int) bool {
		return todayTotals[todayModels[i]].output > todayTotals[todayModels[j]].output
	})

	if len(todayModels) > 0 {
		section("TODAY", today)
		for _, m := range todayModels {
			s := todayTotals[m]
			fmt.Printf("  %-26s  %10s in  /  %12s out\n",
				shortM(m), commas(s.input), commas(s.output))
		}
	}

	// ── Last N days by model ───────────────────────────────────────
	section(fmt.Sprintf("LAST %d DAYS", *days), "by model")

	// Aggregate all days → per model
	windowStats := map[string]*modelStat{}
	for k, s := range dayStats {
		if windowStats[k.model] == nil {
			windowStats[k.model] = &modelStat{}
		}
		ws := windowStats[k.model]
		ws.input += s.input
		ws.output += s.output
		ws.messages += s.messages
	}

	// Sort by output desc
	var windowModels []string
	for m := range windowStats {
		windowModels = append(windowModels, m)
	}
	sort.Slice(windowModels, func(i, j int) bool {
		return windowStats[windowModels[i]].output > windowStats[windowModels[j]].output
	})

	var totalIn, totalOut, totalMsgs int64
	fmt.Printf("  %s%-26s  %10s    %12s    %8s%s\n", bold, "Model", "Input", "Output", "Msgs", reset)
	fmt.Println("  " + strings.Repeat("─", 62))
	for _, m := range windowModels {
		s := windowStats[m]
		fmt.Printf("  %-26s  %10s    %12s    %8s\n",
			shortM(m), commas(s.input), commas(s.output), commas(s.messages))
		totalIn += s.input
		totalOut += s.output
		totalMsgs += s.messages
	}
	fmt.Println("  " + strings.Repeat("─", 62))
	fmt.Printf("  %s%-26s  %10s    %12s    %8s%s\n",
		bold, "Total", commas(totalIn), commas(totalOut), commas(totalMsgs), reset)

	// ── Daily chart ────────────────────────────────────────────────
	section(fmt.Sprintf("DAILY CHART", ), fmt.Sprintf("last %d days · total tokens", *days))

	// Collect dates and daily totals
	type dayTotal struct {
		date string
		toks int64
	}
	dailyMap := map[string]int64{}
	for k, s := range dayStats {
		dailyMap[k.date] += s.input + s.output
	}
	var dailyList []dayTotal
	for date, toks := range dailyMap {
		dailyList = append(dailyList, dayTotal{date, toks})
	}
	sort.Slice(dailyList, func(i, j int) bool {
		return dailyList[i].date < dailyList[j].date
	})

	// Find max for bar scaling
	var maxToks int64
	for _, d := range dailyList {
		if d.toks > maxToks {
			maxToks = d.toks
		}
	}

	for _, d := range dailyList {
		isToday := ""
		if d.date == today {
			isToday = yellow + " ← today" + reset
		}
		fmt.Printf("  %s  %s  %12s%s\n",
			d.date, bar(d.toks, maxToks, 24), commas(d.toks), isToday)
	}

	// ── All time ───────────────────────────────────────────────────
	section("ALL TIME", fmt.Sprintf("%d session files", fileCount))

	var allModels []string
	for m := range allStats {
		allModels = append(allModels, m)
	}
	sort.Slice(allModels, func(i, j int) bool {
		return allStats[allModels[i]].output > allStats[allModels[j]].output
	})

	var atIn, atOut, atMsgs int64
	fmt.Printf("  %s%-26s  %10s    %12s    %10s    %10s%s\n",
		bold, "Model", "Input", "Output", "Cache read", "Msgs", reset)
	fmt.Println("  " + strings.Repeat("─", 72))
	for _, m := range allModels {
		s := allStats[m]
		fmt.Printf("  %-26s  %10s    %12s    %10s    %10s\n",
			shortM(m), commas(s.input), commas(s.output), commas(s.cacheR), commas(s.messages))
		atIn += s.input
		atOut += s.output
		atMsgs += s.messages
	}
	fmt.Println("  " + strings.Repeat("─", 72))
	fmt.Printf("  %s%-26s  %10s    %12s    %10s    %10s%s\n",
		bold, "Total", commas(atIn), commas(atOut), dim+"—"+reset, commas(atMsgs), reset)

	if totalCost > 0 {
		fmt.Printf("\n  %sTotal cost (where tracked)%s  %s$%.4f USD%s\n",
			dim, reset, yellow, totalCost, reset)
	}

	// ── Tip ───────────────────────────────────────────────────────
	fmt.Printf("\n%sData source:%s ~/.claude/projects/**/*.jsonl  ·  no auth required\n",
		dim, reset)
	fmt.Printf("%sclaude-report --days 30  for 30-day window%s\n\n", dim, reset)
}
