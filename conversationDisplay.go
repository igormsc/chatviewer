package main

import (
	"fmt"
	"strings"
)

func displayConversation(conv *Conversation) {
	fmt.Printf("\n%s%s%s\n", ColorBrightCyan, strings.Repeat("═", 80), ColorReset)
	fmt.Printf("%sConversation:%s %s%s%s\n", TitleColor, ColorReset, StyleBold+ColorBrightWhite, conv.Title, ColorReset)

	fmt.Printf("%sID:%s %s | %sCreated:%s %s | %sUpdated:%s %s\n",
		IDColor, ColorReset, conv.ID[:8], DateColor, ColorReset, conv.InsertedAt.Format("2006-01-02 15:04:05"), DateColor, ColorReset, conv.UpdatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("%s%s%s\n", ColorBrightCyan, strings.Repeat("═", 80), ColorReset)

	if len(conv.LinearizedMessages) == 0 {
		fmt.Printf("%sNo messages found or could not linearize conversation.%s\n", ColorYellow, ColorReset)
		return
	}

	for i, msg := range conv.LinearizedMessages {
		fmt.Printf("\n%s%s Message %s%d%s %s%s\n", LineColor, strings.Repeat("─", 30), MessageNumberColor, i+1, LineColor, strings.Repeat("─", 30), ColorReset)
		fmt.Printf("%s\n", ColorReset)

		if len(msg.Fragments) > 0 {
			for _, frag := range msg.Fragments {
				var fragColor string
				switch frag.Type {
				case "REQUEST":
					fragColor = ColorBrightGreen
				case "RESPONSE":
					fragColor = ColorBrightBlue
				case "THINK":
					fragColor = ColorCyan
				default:
					fragColor = ColorGray
				}
				fmt.Printf("%s[%s]:\n%s%s\n\n", fragColor, frag.Type, frag.Content, ColorReset)
			}
		}
	}

	fmt.Printf("\n%s%s%s\n", ColorBrightCyan, strings.Repeat("═", 80), ColorReset)
	fmt.Printf("%sEnd of conversation%s\n", StyleDim+ColorGray, ColorReset)
}
