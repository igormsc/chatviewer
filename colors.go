package main

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorGray   = "\033[90m"

	ColorBrightRed    = "\033[91m"
	ColorBrightGreen  = "\033[92m"
	ColorBrightYellow = "\033[93m"
	ColorBrightBlue   = "\033[94m"
	ColorBrightPurple = "\033[95m"
	ColorBrightCyan   = "\033[96m"
	ColorBrightWhite  = "\033[97m"

	BgRed    = "\033[41m"
	BgGreen  = "\033[42m"
	BgYellow = "\033[43m"
	BgBlue   = "\033[44m"
	BgPurple = "\033[45m"
	BgCyan   = "\033[46m"
	BgWhite  = "\033[47m"

	StyleBold      = "\033[1m"
	StyleDim       = "\033[2m"
	StyleItalic    = "\033[3m"
	StyleUnderline = "\033[4m"
	StyleBlink     = "\033[5m"
	StyleReverse   = "\033[7m"
)

func ColorText(text string, colorCode string) string {
	return colorCode + text + ColorReset
}

func ColorBold(text string, colorCode string) string {
	return StyleBold + colorCode + text + ColorReset
}

var (
	SeparatorStyle = StyleDim + ColorGray

	UserColor      = ColorBrightGreen
	AssistantColor = ColorBrightBlue
	ThinkingColor  = ColorBrightPurple
	SystemColor    = ColorBrightYellow
	MetaColor      = ColorBrightCyan

	MessageNumberColor = StyleBold + ColorBrightCyan
	LineColor          = ColorGray
	TitleColor         = StyleBold + ColorBrightWhite
	IDColor            = ColorGray
	DateColor          = ColorYellow
	WarningColor       = StyleBold + ColorBrightYellow
	ErrorColor         = StyleBold + ColorBrightRed
	SuccessColor       = StyleBold + ColorBrightGreen
)
