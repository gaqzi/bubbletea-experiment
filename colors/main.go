package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"github.com/gaqzi/bubbletea-experiment/colors/termstyle"
)

// ColorInfo holds the semantic meaning and usage for each color
type ColorInfo struct {
	Name    string
	Color   lipgloss.Color
	Usage   string
	Example string
}

func main() {
	fmt.Println(renderHeader())
	fmt.Println()
	fmt.Println(renderSemanticStyles())
	fmt.Println()
	fmt.Println(renderSemanticColors())
	fmt.Println()
	fmt.Println(renderBasicANSI())
	fmt.Println()
	fmt.Println(renderBrightANSI())
	fmt.Println()
	fmt.Println(renderTextStyles())
	fmt.Println()
	fmt.Println(renderUsageGuide())
	fmt.Println()
	fmt.Println(renderCopyPasteExample())
	fmt.Println()
	fmt.Println(demonstrateRealUsage())
}

func renderHeader() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Underline(true).
		Padding(1, 0)

	return headerStyle.Render("Terminal Color Reference & Usage Guide")
}

func renderSemanticStyles() string {
	title := lipgloss.NewStyle().Bold(true).Render("SEMANTIC STYLES (termstyle package)")

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")
	lines = append(lines, termstyle.Muted.Render("// Import: \"github.com/gaqzi/bubbletea-experiment/colors/termstyle\""))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Error", termstyle.Error.Render("❌ Error messages, failures")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Success", termstyle.Success.Render("✅ Success, completion")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Warning", termstyle.Warning.Render("⚠️  Warnings, caution")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Info", termstyle.Info.Render("ℹ️  Information, links")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Muted", termstyle.Muted.Render("(Secondary text, comments)")))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Normal", termstyle.Normal.Render("Regular text")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Emphasis", termstyle.Emphasis.Render("Important text")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Header", termstyle.Header.Render("Section Headers")))
	lines = append(lines, fmt.Sprintf("%-15s = %s", "termstyle.Selected", termstyle.Selected.Render("Selected items")))

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderSemanticColors() string {
	title := lipgloss.NewStyle().Bold(true).Render("SEMANTIC COLORS (Recommended Usage)")

	semanticColors := []ColorInfo{
		{"ERROR", "1", "Error messages, failures, dangerous actions", "❌ File not found"},
		{"SUCCESS", "2", "Success messages, completion, safe actions", "✅ Operation completed"},
		{"WARNING", "3", "Warnings, caution, pending states", "⚠️  Unsaved changes"},
		{"INFO", "4", "Information, links, secondary content", "ℹ️  See documentation"},
		{"MUTED", "8", "Secondary text, comments, less important info", "(Press q to quit)"},
	}

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for _, color := range semanticColors {
		colorStyle := lipgloss.NewStyle().Foreground(color.Color)

		line := fmt.Sprintf(
			"%-8s %s  %-45s %s",
			color.Name,
			colorStyle.Render("█████"),
			color.Usage,
			colorStyle.Render(color.Example),
		)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderBasicANSI() string {
	title := lipgloss.NewStyle().Bold(true).Render("BASIC ANSI COLORS (0-7)")

	basicColors := []ColorInfo{
		{"Black", "0", "Rarely used directly", "Black text"},
		{"Red", "1", "🔴 Errors, failures", "Error: Command failed"},
		{"Green", "2", "🟢 Success, completion", "Success: File saved"},
		{"Yellow", "3", "🟡 Warnings, caution", "Warning: Disk space low"},
		{"Blue", "4", "🔵 Information, links", "Info: Check the docs"},
		{"Magenta", "5", "🟣 Special highlighting", "Special: Debug mode"},
		{"Cyan", "6", "🔷 Accent, technical info", "Note: API endpoint"},
		{"White", "7", "Normal text (avoid, use default)", "Regular text"},
	}

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, color := range basicColors {
		colorStyle := lipgloss.NewStyle().Foreground(color.Color)

		line := fmt.Sprintf(
			"%d %-8s %s  %-30s %s",
			i,
			color.Name,
			colorStyle.Render("█████"),
			color.Usage,
			colorStyle.Render(color.Example),
		)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderBrightANSI() string {
	title := lipgloss.NewStyle().Bold(true).Render("BRIGHT ANSI COLORS (8-15)")

	brightColors := []ColorInfo{
		{"Bright Black", "8", "🔘 Muted/gray text (MOST USEFUL)", "// This is a comment"},
		{"Bright Red", "9", "🔴 Severe errors", "FATAL: System failure"},
		{"Bright Green", "10", "🟢 Emphasized success", "DONE: All tests passed"},
		{"Bright Yellow", "11", "🟡 Important warnings", "CAUTION: Irreversible action"},
		{"Bright Blue", "12", "🔵 Highlighted info", "TIP: Use --help for options"},
		{"Bright Magenta", "13", "🟣 Brand colors, special", "MyApp v2.1.0"},
		{"Bright Cyan", "14", "🔷 Code, technical", "$ git commit -m 'fix'"},
		{"Bright White", "15", "Emphasized text", "IMPORTANT: Read this"},
	}

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, color := range brightColors {
		colorStyle := lipgloss.NewStyle().Foreground(color.Color)

		line := fmt.Sprintf(
			"%-2d %-13s %s  %-30s %s",
			i+8,
			color.Name,
			colorStyle.Render("█████"),
			color.Usage,
			colorStyle.Render(color.Example),
		)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderTextStyles() string {
	title := lipgloss.NewStyle().Bold(true).Render("TEXT STYLES (Theme-Independent)")

	normalStyle := lipgloss.NewStyle()
	boldStyle := lipgloss.NewStyle().Bold(true)
	underlineStyle := lipgloss.NewStyle().Underline(true)
	reverseStyle := lipgloss.NewStyle().Reverse(true)
	italicStyle := lipgloss.NewStyle().Italic(true)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-12s %s", "Normal", normalStyle.Render("Regular text - use for most content")))
	lines = append(lines, fmt.Sprintf("%-12s %s", "Bold", boldStyle.Render("Important text - headers, emphasis")))
	lines = append(lines, fmt.Sprintf("%-12s %s", "Underline", underlineStyle.Render("Headers, links - use sparingly")))
	lines = append(lines, fmt.Sprintf("%-12s %s", "Reverse", reverseStyle.Render(" Selected items - works in all themes ")))
	lines = append(lines, fmt.Sprintf("%-12s %s", "Italic", italicStyle.Render("Comments, metadata - not all terminals support")))

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderUsageGuide() string {
	title := lipgloss.NewStyle().Bold(true).Render("USAGE GUIDELINES")

	guideStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	guidelines := []string{
		"✅ DO: Use colors for semantic meaning (red=error, green=success)",
		"✅ DO: Use bright black (8) for muted/secondary text",
		"✅ DO: Use reverse video for selections",
		"✅ DO: Use bold for emphasis",
		"✅ DO: Test in both light and dark terminal themes",
		"",
		"❌ DON'T: Use colors for pure aesthetics",
		"❌ DON'T: Assume specific color appearance",
		"❌ DON'T: Use color as the only way to convey information",
		"❌ DON'T: Override colors unless you have semantic meaning",
		"❌ DON'T: Use more than 3-4 colors in a single interface",
	}

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for _, guideline := range guidelines {
		if guideline == "" {
			lines = append(lines, "")
		} else {
			lines = append(lines, guideStyle.Render(guideline))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderCopyPasteExample() string {
	title := lipgloss.NewStyle().Bold(true).Render("USAGE EXAMPLE")

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")
	lines = append(lines, termstyle.Muted.Render("// In your CLI application:"))
	lines = append(lines, "")
	lines = append(lines, `import "github.com/gaqzi/bubbletea-experiment/colors/termstyle"`)
	lines = append(lines, "")
	lines = append(lines, `fmt.Println(termstyle.Error.Render("Connection failed"))`)
	lines = append(lines, `fmt.Println(termstyle.Success.Render("File saved successfully"))`)
	lines = append(lines, `fmt.Println(termstyle.Warning.Render("Unsaved changes"))`)
	lines = append(lines, `fmt.Println(termstyle.Muted.Render("(Press q to quit)"))`)
	lines = append(lines, "")
	lines = append(lines, termstyle.Muted.Render("// For menus and selections:"))
	lines = append(lines, "")
	lines = append(lines, `items := []string{"Option 1", "Option 2", "Option 3"}`)
	lines = append(lines, `for i, item := range items {`)
	lines = append(lines, `    if i == selected {`)
	lines = append(lines, `        fmt.Println(termstyle.Selected.Render("▶ " + item))`)
	lines = append(lines, `    } else {`)
	lines = append(lines, `        fmt.Println(termstyle.Normal.Render("  " + item))`)
	lines = append(lines, `    }`)
	lines = append(lines, `}`)

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// Example of how to use in your applications
func demonstrateRealUsage() string {
	var lines []string
	lines = append(lines, termstyle.Header.Render("REAL USAGE DEMONSTRATION:"))
	lines = append(lines, "")
	lines = append(lines, termstyle.Error.Render("❌ Connection failed: Unable to reach server"))
	lines = append(lines, termstyle.Success.Render("✅ File uploaded successfully"))
	lines = append(lines, termstyle.Warning.Render("⚠️  Warning: This action cannot be undone"))
	lines = append(lines, termstyle.Muted.Render("(Use arrow keys to navigate)"))
	lines = append(lines, "")
	lines = append(lines, "  Option 1")
	lines = append(lines, termstyle.Selected.Render("▶ Option 2"))
	lines = append(lines, "  Option 3")

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
