package theme

import "github.com/charmbracelet/lipgloss"

// ctrl theme — pure black background with hot pink accents.
// No grey at all.
func init() {
	RegisterTheme("ctrl", &ctrlTheme{BaseTheme: ctrlBase()})
}

type ctrlTheme struct{ BaseTheme }

func c(dark, light string) lipgloss.AdaptiveColor {
	return lipgloss.AdaptiveColor{Dark: dark, Light: light}
}

func ctrlBase() BaseTheme {
	return BaseTheme{
		// Brand
		PrimaryColor:   c("#ffb1c5", "#ff006f"),
		SecondaryColor: c("#ff69b4", "#cc0055"),
		AccentColor:    c("#ff1493", "#cc0055"),

		// Status
		ErrorColor:   c("#ff4444", "#cc0000"),
		WarningColor: c("#ffb1c5", "#ff006f"),
		SuccessColor: c("#ff69b4", "#cc0055"),
		InfoColor:    c("#ffb1c5", "#ff006f"),

		// Text — white on black, pink for emphasis
		TextColor:           c("#ffffff", "#111111"),
		TextMutedColor:      c("#ffb1c5", "#cc0055"),
		TextEmphasizedColor: c("#ffb1c5", "#ff006f"),

		// Backgrounds — pure black
		BackgroundColor:          c("#000000", "#ffffff"),
		BackgroundSecondaryColor: c("#0a0a0a", "#f5f5f5"),
		BackgroundDarkerColor:    c("#111111", "#eeeeee"),

		// Borders — pink, no grey
		BorderNormalColor:  c("#ff006f", "#cc0055"),
		BorderFocusedColor: c("#ffb1c5", "#ff006f"),
		BorderDimColor:     c("#6b0030", "#cc88aa"),

		// Diff
		DiffAddedColor:               c("#ff69b4", "#cc0055"),
		DiffRemovedColor:             c("#ff4444", "#cc0000"),
		DiffContextColor:             c("#ffffff", "#111111"),
		DiffHunkHeaderColor:          c("#ffb1c5", "#ff006f"),
		DiffHighlightAddedColor:      c("#ff69b4", "#cc0055"),
		DiffHighlightRemovedColor:    c("#ff4444", "#cc0000"),
		DiffAddedBgColor:             c("#0a0a0a", "#f5f5f5"),
		DiffRemovedBgColor:           c("#0a0a0a", "#f5f5f5"),
		DiffContextBgColor:           c("#000000", "#ffffff"),
		DiffLineNumberColor:          c("#ffb1c5", "#cc0055"),
		DiffAddedLineNumberBgColor:   c("#111111", "#eeeeee"),
		DiffRemovedLineNumberBgColor: c("#111111", "#eeeeee"),

		// Markdown
		MarkdownTextColor:             c("#ffffff", "#111111"),
		MarkdownHeadingColor:          c("#ff006f", "#cc0055"),
		MarkdownLinkColor:             c("#ff69b4", "#cc0055"),
		MarkdownLinkTextColor:         c("#ffb1c5", "#ff006f"),
		MarkdownCodeColor:             c("#ff1493", "#cc0055"),
		MarkdownBlockQuoteColor:       c("#ffb1c5", "#cc0055"),
		MarkdownEmphColor:             c("#ff69b4", "#cc0055"),
		MarkdownStrongColor:           c("#ff006f", "#cc0055"),
		MarkdownHorizontalRuleColor:   c("#6b0030", "#cc88aa"),
		MarkdownListItemColor:         c("#ffffff", "#111111"),
		MarkdownListEnumerationColor:  c("#ffb1c5", "#ff006f"),
		MarkdownImageColor:            c("#ff69b4", "#cc0055"),
		MarkdownImageTextColor:        c("#ffb1c5", "#ff006f"),
		MarkdownCodeBlockColor:        c("#111111", "#eeeeee"),

		// Syntax
		SyntaxCommentColor:     c("#6b0030", "#cc88aa"),
		SyntaxKeywordColor:     c("#ff006f", "#cc0055"),
		SyntaxFunctionColor:    c("#ff69b4", "#cc0055"),
		SyntaxVariableColor:    c("#ffb1c5", "#ff006f"),
		SyntaxStringColor:      c("#ff1493", "#cc0055"),
		SyntaxNumberColor:      c("#ff69b4", "#cc0055"),
		SyntaxTypeColor:        c("#ffb1c5", "#ff006f"),
		SyntaxOperatorColor:    c("#ff006f", "#cc0055"),
		SyntaxPunctuationColor: c("#ffffff", "#111111"),
	}
}
