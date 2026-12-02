package docparser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	xhtml "golang.org/x/net/html"
)

var (
	// Rich merged cells retain their HTML to preserve markup and links.
	complexSpanTablePattern = regexp.MustCompile(`(?i)\browspan\s*=\s*["']?(?:[2-9]|\d{2,})|\bcolspan\s*=\s*["']?(?:[3-9]|\d{2,})`)
	simpleSpanTablePattern  = regexp.MustCompile(`(?is)^(?:[^<]|</?(?:table|tbody|thead|tfoot|tr|td|th)\b[^>]*>)*$`)
	// htmlTableBlockPattern matches a single (non-nested) <table>...</table>
	// block, the form OCR/layout engines such as PaddleOCR-VL emit tables in.
	htmlTableBlockPattern = regexp.MustCompile(`(?is)<table\b[^>]*>.*?</table>`)

	// fencedCodeBlockPattern matches CommonMark fenced code blocks so HTML
	// <table> examples inside them are left untouched.
	fencedCodeBlockPattern = regexp.MustCompile("(?s)(?:```|~~~)[^\\n]*\\n.*?(?:```|~~~)")

	// htmlSpanAttrPattern detects rowspan/colspan values greater than 1, which
	// Markdown tables cannot represent; such tables keep their HTML form
	// (attributes stripped) instead. Span values of 1 (and the invalid 0) do
	// not merge anything and must stay convertible.
	htmlSpanAttrPattern = regexp.MustCompile(`(?i)\b(?:row|col)span\s*=\s*["']?(?:[2-9]|\d{2,})`)

	// htmlTableRowPattern matches the opening <tr> tag of each table row, used
	// to put every row on its own line so the chunker can split degraded HTML
	// tables at "\n" boundaries.
	htmlTableRowPattern = regexp.MustCompile(`(?i)<tr\b`)

	// markdownTableSeparatorPattern matches the |---| delimiter row that a
	// valid GFM table must contain. The repeating column group is optional so
	// single-column tables (|---|) are accepted; requiring two or more columns
	// discarded successful conversions of MinerU figure/TOC tables.
	markdownTableSeparatorPattern = regexp.MustCompile(`(?m)^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
)

// NormalizeHTMLTables rewrites inline HTML <table> blocks embedded in OCR
// markdown output. PaddleOCR-VL emits tables as HTML with per-cell text-align
// styles, which (1) waste tokens on layout markup and (2) are not recognized
// by the chunker's table-protection logic, so large tables get split mid-row.
//
// Each table block is converted to a GFM Markdown table when possible. Tables
// that use rowspan/colspan (which Markdown cannot express), or that the
// converter cannot turn into a valid GFM table (cell <br>, nested lists, …),
// fall back to presentational-attribute stripping plus one row per line so
// the chunker can still split on "\n". Tables inside fenced code blocks are
// left unchanged.
func NormalizeHTMLTables(md string) string {
	return normalizeHTMLTables(md, false)
}

// NormalizeOCRHTMLTables may expand simple OCR spans where Markdown is needed
// for row-level indexing. Imported rich HTML retains its merged structure.
func NormalizeOCRHTMLTables(md string) string {
	return normalizeHTMLTables(md, true)
}

func normalizeHTMLTables(md string, expandSpans bool) string {
	if !strings.Contains(strings.ToLower(md), "<table") {
		return md
	}

	locs := htmlTableBlockPattern.FindAllStringIndex(md, -1)
	if len(locs) == 0 {
		return md
	}

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			table.NewTablePlugin(),
		),
	)
	fences := fencedCodeBlockPattern.FindAllStringIndex(md, -1)

	var b strings.Builder
	last := 0
	for _, loc := range locs {
		b.WriteString(md[last:loc[0]])
		block := md[loc[0]:loc[1]]
		if indexInsideSpans(loc[0], fences) {
			b.WriteString(block)
			last = loc[1]
			continue
		}
		// Isolate the rewritten table with blank lines without stacking pads
		// on repeated NormalizeHTMLTables calls.
		out := strings.TrimRight(b.String(), "\n")
		b.Reset()
		b.WriteString(out)
		b.WriteString("\n\n")
		b.WriteString(normalizeOneHTMLTable(conv, block, expandSpans))
		last = loc[1]
		for last < len(md) && md[last] == '\n' {
			last++
		}
		b.WriteString("\n\n")
	}
	b.WriteString(md[last:])
	return b.String()
}

func normalizeOneHTMLTable(conv *converter.Converter, block string, expandSpans bool) string {
	fallback := func() string {
		return splitHTMLTableRows(stripHTMLLayoutAttrs(block))
	}
	if htmlSpanAttrPattern.MatchString(block) {
		if expandSpans && len(htmlTableRowPattern.FindAllStringIndex(block, 2)) == 2 && simpleSpanTablePattern.MatchString(block) && !complexSpanTablePattern.MatchString(block) {
			if converted, err := expandHTMLTableBlockToMarkdown(block); err == nil {
				return converted
			}
		}
		return fallback()
	}
	converted, err := conv.ConvertString(block)
	if err != nil {
		return fallback()
	}
	converted = unescapeMarkdownImageSyntax(strings.TrimSpace(converted))
	if converted == "" || !markdownTableSeparatorPattern.MatchString(converted) {
		return fallback()
	}
	return converted
}

func indexInsideSpans(pos int, spans [][]int) bool {
	for _, s := range spans {
		if pos >= s[0] && pos < s[1] {
			return true
		}
	}
	return false
}

// stripHTMLLayoutAttrs removes presentational attributes from an HTML fragment
// while preserving structural attributes (rowspan/colspan) and text content.
func stripHTMLLayoutAttrs(fragment string) string {
	// Tokenize so text, comments and values of semantic attributes cannot be
	// mistaken for layout attributes. Keep text and comments verbatim.
	tokenizer := xhtml.NewTokenizer(strings.NewReader(fragment))
	var out strings.Builder
	for {
		kind := tokenizer.Next()
		raw := string(tokenizer.Raw())
		if kind == xhtml.ErrorToken {
			out.WriteString(raw)
			return out.String()
		}
		if kind != xhtml.StartTagToken && kind != xhtml.SelfClosingTagToken {
			out.WriteString(raw)
			continue
		}
		token := tokenizer.Token()
		attrs := token.Attr[:0]
		changed := false
		for _, attr := range token.Attr {
			switch attr.Key {
			case "style", "class", "align", "valign", "width", "height", "bgcolor":
				changed = true
			default:
				attrs = append(attrs, attr)
			}
		}
		if changed {
			token.Attr = attrs
			out.WriteString(token.String())
		} else {
			out.WriteString(raw)
		}
	}
}

// splitHTMLTableRows puts each table row on its own line. The chunker splits
// on "\n", so a single-line HTML table would otherwise be unsplittable and get
// force-cut at the absolute max size. Whitespace between tags is insignificant
// in HTML, and newlines are only inserted before <tr> (never inside a tag).
// A <tr> that already starts on its own line is left alone.
func splitHTMLTableRows(block string) string {
	locs := htmlTableRowPattern.FindAllStringIndex(block, -1)
	if len(locs) == 0 {
		return strings.TrimSpace(block)
	}
	var b strings.Builder
	last := 0
	for _, loc := range locs {
		b.WriteString(block[last:loc[0]])
		if loc[0] == 0 || block[loc[0]-1] != '\n' {
			b.WriteByte('\n')
		}
		b.WriteString(block[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(block[last:])
	return strings.TrimSpace(b.String())
}

func expandHTMLTableBlockToMarkdown(block string) (string, error) {
	node, err := xhtml.Parse(strings.NewReader(block))
	if err != nil {
		return "", fmt.Errorf("parse html table block: %w", err)
	}

	tableNode := findFirstElement(node, "table")
	if tableNode == nil {
		return "", fmt.Errorf("html table block does not contain a table element")
	}

	rows, err := extractTableRows(tableNode)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("html table block does not contain rows")
	}

	return renderMarkdownTable(rows), nil
}

func findFirstElement(node *xhtml.Node, tag string) *xhtml.Node {
	if node == nil {
		return nil
	}
	if node.Type == xhtml.ElementNode && strings.EqualFold(node.Data, tag) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findFirstElement(child, tag); found != nil {
			return found
		}
	}
	return nil
}

func extractTableRows(tableNode *xhtml.Node) ([][]string, error) {
	rows := make([][]string, 0)
	pendingRowspans := map[int]int{}
	maxCols := 0

	for rowNode := nextTableRow(tableNode.FirstChild); rowNode != nil; rowNode = nextTableRow(rowNode.NextSibling) {
		row := make([]string, 0)
		columnIndex := 0
		hasCell := false

		consumePending := func() {
			for remaining, ok := pendingRowspans[columnIndex]; ok && remaining > 0; remaining, ok = pendingRowspans[columnIndex] {
				row = append(row, "")
				remaining--
				if remaining == 0 {
					delete(pendingRowspans, columnIndex)
				} else {
					pendingRowspans[columnIndex] = remaining
				}
				columnIndex++
			}
		}

		consumePending()

		for cellNode := nextTableCell(rowNode.FirstChild); cellNode != nil; cellNode = nextTableCell(cellNode.NextSibling) {
			hasCell = true
			consumePending()

			colspan := parseSpanAttr(cellNode, "colspan")
			rowspan := parseSpanAttr(cellNode, "rowspan")
			if colspan < 1 {
				colspan = 1
			}
			if rowspan < 1 {
				rowspan = 1
			}

			row = append(row, extractCellText(cellNode))
			for i := 1; i < colspan; i++ {
				row = append(row, "")
			}

			if rowspan > 1 {
				for i := 0; i < colspan; i++ {
					pendingRowspans[columnIndex+i] = rowspan - 1
				}
			}

			columnIndex += colspan
		}

		consumePending()

		if !hasCell && len(row) == 0 {
			continue
		}

		if len(row) > 256 || len(rows) >= 512 {
			return nil, fmt.Errorf("table spans exceed Markdown grid limits")
		}
		if len(row) > maxCols {
			maxCols = len(row)
		}
		rows = append(rows, row)
	}

	if maxCols == 0 {
		return nil, nil
	}

	for index := range rows {
		for len(rows[index]) < maxCols {
			rows[index] = append(rows[index], "")
		}
	}

	return rows, nil
}

func nextTableRow(node *xhtml.Node) *xhtml.Node {
	for current := node; current != nil; current = current.NextSibling {
		if current.Type == xhtml.ElementNode && strings.EqualFold(current.Data, "tr") {
			return current
		}
		if current.Type == xhtml.ElementNode && (strings.EqualFold(current.Data, "thead") || strings.EqualFold(current.Data, "tbody") || strings.EqualFold(current.Data, "tfoot")) {
			if nested := nextTableRow(current.FirstChild); nested != nil {
				return nested
			}
		}
	}
	return nil
}

func nextTableCell(node *xhtml.Node) *xhtml.Node {
	for current := node; current != nil; current = current.NextSibling {
		if current.Type == xhtml.ElementNode && (strings.EqualFold(current.Data, "td") || strings.EqualFold(current.Data, "th")) {
			return current
		}
	}
	return nil
}

func parseSpanAttr(node *xhtml.Node, name string) int {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			value, err := strconv.Atoi(strings.TrimSpace(attr.Val))
			if err == nil && value > 0 && value <= 16 {
				return value
			}
		}
	}
	return 1
}

func extractCellText(node *xhtml.Node) string {
	var builder strings.Builder
	collectCellText(node, &builder)
	return strings.Join(strings.Fields(builder.String()), " ")
}

func collectCellText(node *xhtml.Node, builder *strings.Builder) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		switch child.Type {
		case xhtml.TextNode:
			builder.WriteString(child.Data)
		case xhtml.ElementNode:
			if strings.EqualFold(child.Data, "br") {
				builder.WriteString(" ")
				continue
			}
			if strings.EqualFold(child.Data, "img") {
				for _, attr := range child.Attr {
					if strings.EqualFold(attr.Key, "alt") && strings.TrimSpace(attr.Val) != "" {
						builder.WriteString(attr.Val)
						builder.WriteString(" ")
						break
					}
				}
				continue
			}
			collectCellText(child, builder)
			if strings.EqualFold(child.Data, "p") || strings.EqualFold(child.Data, "div") {
				builder.WriteString(" ")
			}
		}
	}
}

func renderMarkdownTable(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}

	columnCount := 0
	for _, row := range rows {
		if len(row) > columnCount {
			columnCount = len(row)
		}
	}
	if columnCount == 0 {
		return ""
	}

	var builder strings.Builder
	builder.WriteString(renderMarkdownTableRow(rows[0], columnCount))
	builder.WriteByte('\n')
	builder.WriteString(renderMarkdownTableSeparator(columnCount))
	for _, row := range rows[1:] {
		builder.WriteByte('\n')
		builder.WriteString(renderMarkdownTableRow(row, columnCount))
	}

	return builder.String()
}

func renderMarkdownTableRow(row []string, columnCount int) string {
	var builder strings.Builder
	builder.WriteString("|")
	for index := 0; index < columnCount; index++ {
		cell := ""
		if index < len(row) {
			cell = escapeMarkdownTableCell(row[index])
		}
		builder.WriteString(" ")
		builder.WriteString(cell)
		builder.WriteString(" |")
	}
	return builder.String()
}

func renderMarkdownTableSeparator(columnCount int) string {
	var builder strings.Builder
	builder.WriteString("|")
	for index := 0; index < columnCount; index++ {
		builder.WriteString(" --- |")
	}
	return builder.String()
}

func escapeMarkdownTableCell(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "|", "\\|")
	return strings.TrimSpace(value)
}

// splitHTMLTableRows puts each table row on its own line so the chunker can
// still split degraded HTML tables at "\n" boundaries.
