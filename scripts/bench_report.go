//go:build ignore

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"
)

type ginkgoSuiteReport struct {
	SpecReports []ginkgoSpecReport `json:"SpecReports"`
}

type ginkgoSpecReport struct {
	LeafNodeType  string              `json:"LeafNodeType"`
	LeafNodeText  string              `json:"LeafNodeText"`
	State         string              `json:"State"`
	ReportEntries []ginkgoReportEntry `json:"ReportEntries"`
}

type ginkgoReportEntry struct {
	Name  string            `json:"Name"`
	Value ginkgoReportValue `json:"Value"`
}

type ginkgoReportValue struct {
	AsJSON string `json:"AsJSON"`
}

type gmeasureExperiment struct {
	Name         string                `json:"Name"`
	Measurements []gmeasureMeasurement `json:"Measurements"`
}

type gmeasureMeasurement struct {
	Name      string          `json:"Name"`
	Durations []time.Duration `json:"Durations"`
}

type stats struct {
	n      int
	min    time.Duration
	median time.Duration
	mean   time.Duration
	max    time.Duration
}

func computeStats(durations []time.Duration) stats {
	if len(durations) == 0 {
		return stats{}
	}
	sorted := slices.Clone(durations)
	slices.Sort(sorted)

	var sum int64
	for _, d := range sorted {
		sum += int64(d)
	}
	n := len(sorted)
	var median time.Duration
	if n%2 == 1 {
		median = sorted[n/2]
	} else {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return stats{
		n:      n,
		min:    sorted[0],
		median: median,
		mean:   time.Duration(sum / int64(n)),
		max:    sorted[n-1],
	}
}

func (s stats) value(metric string) time.Duration {
	switch metric {
	case "min":
		return s.min
	case "mean":
		return s.mean
	case "max":
		return s.max
	default:
		return s.median
	}
}

func formatDuration(d time.Duration) string {
	switch {
	case d >= time.Millisecond:
		return fmt.Sprintf("%.2fms", float64(d)/float64(time.Millisecond))
	case d >= time.Microsecond:
		return fmt.Sprintf("%.2fµs", float64(d)/float64(time.Microsecond))
	default:
		return fmt.Sprintf("%dns", d.Nanoseconds())
	}
}

func formatCell(s stats, ok bool, base stats, baseOK bool, metric string) string {
	if !ok {
		return "-"
	}
	val := s.value(metric)
	if !baseOK || base.value(metric) <= 0 {
		return formatDuration(val)
	}
	ratio := float64(val) / float64(base.value(metric))
	return fmt.Sprintf("%s (%.2fx)", formatDuration(val), ratio)
}

func formatSpeedup(fast stats, fastOK bool, slow stats, slowOK bool, metric string) string {
	if !fastOK || !slowOK || fast.value(metric) <= 0 {
		return "-"
	}
	ratio := float64(slow.value(metric)) / float64(fast.value(metric))
	return fmt.Sprintf("%.2fx", ratio)
}

func printTable(headers []string, rows [][]string, rightAlign []bool) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len([]rune(h))
	}
	for _, row := range rows {
		for i, cell := range row {
			if w := len([]rune(cell)); w > widths[i] {
				widths[i] = w
			}
		}
	}

	writeRow := func(cols []string, align []bool) {
		var b strings.Builder
		for i, col := range cols {
			if i > 0 {
				b.WriteString(" | ")
			}
			pad := widths[i] - len([]rune(col))
			if align != nil && align[i] {
				b.WriteString(strings.Repeat(" ", pad))
				b.WriteString(col)
			} else {
				b.WriteString(col)
				b.WriteString(strings.Repeat(" ", pad))
			}
		}
		fmt.Println(b.String())
	}

	writeSep := func(ch string) {
		var b strings.Builder
		for i, w := range widths {
			if i > 0 {
				b.WriteString("-+-")
			}
			b.WriteString(strings.Repeat(ch, w))
		}
		fmt.Println(b.String())
	}

	writeRow(headers, nil)
	writeSep("-")
	for _, row := range rows {
		writeRow(row, rightAlign)
	}
}

func geoMean(ratios []float64) float64 {
	if len(ratios) == 0 {
		return 0
	}
	var logSum float64
	for _, r := range ratios {
		logSum += math.Log(r)
	}
	return math.Exp(logSum / float64(len(ratios)))
}

func formatRatio(ratios []float64) string {
	if len(ratios) == 0 {
		return "-"
	}
	return fmt.Sprintf("%.2fx", geoMean(ratios))
}

func renderExperiment(exp gmeasureExperiment, metric string) bool {
	byMethod := map[string]map[string]stats{}
	var methodOrder []string
	seenMethod := map[string]bool{}
	isSecurity := false

	for _, m := range exp.Measurements {
		if len(m.Durations) == 0 {
			continue
		}
		impl, method, ok := strings.Cut(m.Name, "/")
		if !ok {
			continue
		}
		if impl == "rays-no-security" || impl == "rays-basic-auth" || impl == "rays-basic-auth-noop" {
			isSecurity = true
		}
		if !seenMethod[method] {
			seenMethod[method] = true
			methodOrder = append(methodOrder, method)
		}
		if byMethod[method] == nil {
			byMethod[method] = map[string]stats{}
		}
		byMethod[method][impl] = computeStats(m.Durations)
	}

	if len(methodOrder) == 0 {
		return false
	}

	if isSecurity {
		renderSecurityExperiment(exp.Name, methodOrder, byMethod, metric)
		return true
	}

	renderControllerExperiment(exp.Name, methodOrder, byMethod, metric)
	return true
}

func formatSignedDuration(d time.Duration) string {
	if d < 0 {
		return "-" + formatDuration(-d)
	}
	return "+" + formatDuration(d)
}

func formatMeanDuration(durations []time.Duration) string {
	if len(durations) == 0 {
		return "-"
	}
	var sum int64
	for _, d := range durations {
		sum += int64(d)
	}
	return formatSignedDuration(time.Duration(sum / int64(len(durations))))
}

func renderSecurityExperiment(name string, methodOrder []string, byMethod map[string]map[string]stats, metric string) {
	title := fmt.Sprintf("=== %s (%s of per-request batch averages) ===", name, metric)
	fmt.Println()
	fmt.Println(title)
	fmt.Println()

	headers := []string{
		"Method",
		"fiber (no-sec)",
		"rays (no-sec vs fiber)",
		"rays (noop vs fiber)",
		"fiber (bcrypt)",
		"rays (bcrypt vs fiber)",
		"rays noop / no-sec",
	}
	rightAlign := []bool{false, true, true, true, true, true, true}

	var noSecVsFiber []float64
	var noopVsFiber []float64
	var noopMinusFiber []time.Duration
	var noopVsRaysNoSec []float64
	var noopMinusRaysNoSec []time.Duration
	var basicVsFiberBasic []float64
	var rows [][]string

	for _, method := range methodOrder {
		mStats := byMethod[method]
		fiberNoSec, fiberNoSecOK := mStats["fiber-no-security"]
		raysNoSec, raysNoSecOK := mStats["rays-no-security"]
		raysNoop, raysNoopOK := mStats["rays-basic-auth-noop"]
		fiberBasic, fiberBasicOK := mStats["fiber-basic-auth"]
		raysBasic, raysBasicOK := mStats["rays-basic-auth"]

		fiberNoSecCell := "-"
		if fiberNoSecOK {
			fiberNoSecCell = formatDuration(fiberNoSec.value(metric))
		}
		fiberBasicCell := "-"
		if fiberBasicOK {
			fiberBasicCell = formatDuration(fiberBasic.value(metric))
		}

		rows = append(rows, []string{
			method,
			fiberNoSecCell,
			formatCell(raysNoSec, raysNoSecOK, fiberNoSec, fiberNoSecOK, metric),
			formatCell(raysNoop, raysNoopOK, fiberNoSec, fiberNoSecOK, metric),
			fiberBasicCell,
			formatCell(raysBasic, raysBasicOK, fiberBasic, fiberBasicOK, metric),
			formatSpeedup(raysNoSec, raysNoSecOK, raysNoop, raysNoopOK, metric),
		})

		if fiberNoSecOK && raysNoSecOK && fiberNoSec.value(metric) > 0 && raysNoSec.value(metric) > 0 {
			noSecVsFiber = append(noSecVsFiber, float64(raysNoSec.value(metric))/float64(fiberNoSec.value(metric)))
		}
		if fiberNoSecOK && raysNoopOK && fiberNoSec.value(metric) > 0 && raysNoop.value(metric) > 0 {
			noopVsFiber = append(noopVsFiber, float64(raysNoop.value(metric))/float64(fiberNoSec.value(metric)))
			noopMinusFiber = append(noopMinusFiber, raysNoop.value(metric)-fiberNoSec.value(metric))
		}
		if raysNoSecOK && raysNoopOK && raysNoSec.value(metric) > 0 && raysNoop.value(metric) > 0 {
			noopVsRaysNoSec = append(noopVsRaysNoSec, float64(raysNoop.value(metric))/float64(raysNoSec.value(metric)))
			noopMinusRaysNoSec = append(noopMinusRaysNoSec, raysNoop.value(metric)-raysNoSec.value(metric))
		}
		if fiberBasicOK && raysBasicOK && fiberBasic.value(metric) > 0 && raysBasic.value(metric) > 0 {
			basicVsFiberBasic = append(basicVsFiberBasic, float64(raysBasic.value(metric))/float64(fiberBasic.value(metric)))
		}
	}

	printTable(headers, rows, rightAlign)

	fmt.Println()
	fmt.Println("Summary (geometric mean overhead):")
	fmt.Printf("  %-20s vs %-18s: %s\n", "rays-no-security", "fiber-no-security", formatRatio(noSecVsFiber))
	fmt.Printf("  %-20s vs %-18s: %s (avg %s)\n", "rays-basic-auth-noop", "fiber-no-security", formatRatio(noopVsFiber), formatMeanDuration(noopMinusFiber))
	fmt.Printf("  %-20s /  %-18s: %s (avg %s)\n", "rays-basic-auth-noop", "rays-no-security", formatRatio(noopVsRaysNoSec), formatMeanDuration(noopMinusRaysNoSec))
	fmt.Printf("  %-20s vs %-18s: %s\n", "rays-basic-auth", "fiber-basic-auth", formatRatio(basicVsFiberBasic))
}

func renderControllerExperiment(name string, methodOrder []string, byMethod map[string]map[string]stats, metric string) {
	impls := []string{"fiber", "rays-factory", "rays-strict", "rays-annotated"}

	title := fmt.Sprintf("=== %s (%s of per-request batch averages) ===", name, metric)
	fmt.Println()
	fmt.Println(title)
	fmt.Println()

	headers := []string{
		"Method",
		"fiber",
		"rays-factory (vs fiber)",
		"rays-strict (vs fiber)",
		"rays-annotated (vs fiber)",
		"annotated / factory",
	}
	rightAlign := []bool{false, true, true, true, true, true}

	ratiosByImpl := map[string][]float64{}
	nonHTTPRatiosByImpl := map[string][]float64{}
	var factoryVsAnnotated []float64
	var rows [][]string

	for _, method := range methodOrder {
		mStats := byMethod[method]
		base, baseOK := mStats["fiber"]
		usedFasthttpBaseline := false
		if !baseOK && method == "fasthttp_handler" {
			base, baseOK = byMethod["fasthttp"]["fiber"]
			usedFasthttpBaseline = baseOK
		}

		fiberCell := "-"
		if s, ok := mStats["fiber"]; ok {
			fiberCell = formatDuration(s.value(metric))
		} else if usedFasthttpBaseline {
			fiberCell = fmt.Sprintf("%s (fasthttp baseline)", formatDuration(base.value(metric)))
		}

		factoryStat, factoryOK := mStats["rays-factory"]
		strictStat, strictOK := mStats["rays-strict"]
		annotatedStat, annotatedOK := mStats["rays-annotated"]

		rows = append(rows, []string{
			method,
			fiberCell,
			formatCell(factoryStat, factoryOK, base, baseOK, metric),
			formatCell(strictStat, strictOK, base, baseOK, metric),
			formatCell(annotatedStat, annotatedOK, base, baseOK, metric),
			formatSpeedup(factoryStat, factoryOK, annotatedStat, annotatedOK, metric),
		})

		isHTTP := strings.HasPrefix(method, "http_")
		exactBase, exactBaseOK := mStats["fiber"]
		if exactBaseOK && exactBase.value(metric) > 0 &&
			factoryOK && factoryStat.value(metric) > 0 &&
			strictOK && strictStat.value(metric) > 0 &&
			annotatedOK && annotatedStat.value(metric) > 0 {
			for _, impl := range impls[1:] {
				r := float64(mStats[impl].value(metric)) / float64(exactBase.value(metric))
				ratiosByImpl[impl] = append(ratiosByImpl[impl], r)
				if !isHTTP {
					nonHTTPRatiosByImpl[impl] = append(nonHTTPRatiosByImpl[impl], r)
				}
			}
		}
		if factoryOK && annotatedOK && factoryStat.value(metric) > 0 && !isHTTP {
			factoryVsAnnotated = append(factoryVsAnnotated,
				float64(annotatedStat.value(metric))/float64(factoryStat.value(metric)),
			)
		}
	}

	printTable(headers, rows, rightAlign)

	fmt.Println()
	fmt.Println("Summary (geometric mean overhead vs plain fiber, common methods):")
	for _, impl := range impls[1:] {
		fmt.Printf("  %-15s all methods: %s | fiber/fasthttp methods: %s\n",
			impl,
			formatRatio(ratiosByImpl[impl]),
			formatRatio(nonHTTPRatiosByImpl[impl]),
		)
	}
	if len(factoryVsAnnotated) > 0 {
		fmt.Printf("  annotated duration / factory duration (fiber/fasthttp methods): %.2fx\n",
			geoMean(factoryVsAnnotated))
	}
}

func main() {
	metric := flag.String("metric", "median", "statistic to display: median, mean, min, or max")
	flag.Parse()

	switch *metric {
	case "median", "mean", "min", "max":
	default:
		fmt.Fprintf(os.Stderr, "unsupported metric %q: must be one of median, mean, min, max\n", *metric)
		os.Exit(1)
	}

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: go run scripts/bench_report.go [-metric=median|mean|min|max] <ginkgo-json-report>\n")
		os.Exit(1)
	}

	raw, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read report %q: %v\n", flag.Arg(0), err)
		os.Exit(1)
	}

	var suites []ginkgoSuiteReport
	if err := json.Unmarshal(raw, &suites); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse ginkgo JSON report: %v\n", err)
		os.Exit(1)
	}

	var incompleteSpecs []string
	var experiments []gmeasureExperiment
	for _, suite := range suites {
		for _, spec := range suite.SpecReports {
			switch spec.State {
			case "passed":
			case "skipped":
				continue
			default:
				name := spec.LeafNodeText
				if name == "" {
					name = spec.LeafNodeType
				}
				if name == "" {
					name = "<unnamed spec>"
				}
				state := spec.State
				if state == "" {
					state = "unknown"
				}
				incompleteSpecs = append(incompleteSpecs, fmt.Sprintf("%s (%s)", name, state))
				continue
			}

			for _, entry := range spec.ReportEntries {
				if entry.Value.AsJSON == "" || strings.HasSuffix(entry.Name, "Ranking") {
					continue
				}
				var exp gmeasureExperiment
				if err := json.Unmarshal([]byte(entry.Value.AsJSON), &exp); err != nil {
					continue
				}
				if len(exp.Measurements) == 0 {
					continue
				}
				experiments = append(experiments, exp)
			}
		}
	}

	if len(incompleteSpecs) > 0 {
		fmt.Fprintf(os.Stderr, "incomplete benchmark run in %q: %s\n", flag.Arg(0), strings.Join(incompleteSpecs, ", "))
		os.Exit(1)
	}

	found := 0
	for _, exp := range experiments {
		if renderExperiment(exp, *metric) {
			found++
		}
	}

	if found == 0 {
		fmt.Fprintf(os.Stderr, "no gmeasure benchmark experiments found in %q\n", flag.Arg(0))
		os.Exit(1)
	}
	fmt.Println()
}
