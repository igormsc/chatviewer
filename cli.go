package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func cliLoop() {
	scanner := bufio.NewScanner(os.Stdin)
	currentList := loader.ListConversations()
	searchMode := false
	searchResults := []SearchResult{}

	for {
		clearScreen()
		displayHeader()

		if searchMode && len(searchResults) > 0 {
			displaySearchResults(searchResults)
		} else {
			displayConversationList(currentList)
		}

		if searchMode {
			fmt.Print("\nEnter result number, '/back' to return, '/q' to quit: ")
		} else {
			fmt.Print("\nEnter conversation number, '/s' to search, '/q' to quit: ")
		}

		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		switch {
		case strings.ToLower(input) == "q" || strings.ToLower(input) == "/q":
			fmt.Println("\nGoodbye!")
			return

		case strings.ToLower(input) == "/s" && !searchMode:
			searchMode = true
			fmt.Print("Enter search query: ")
			scanner.Scan()
			query := strings.TrimSpace(scanner.Text())
			if query != "" {
				searchResults = loader.Search(query)
				if len(searchResults) == 0 {
					fmt.Printf("\n%sNo results found for '%s'%s\n",
						WarningColor, query, ColorReset)
					fmt.Print("Press Enter to continue...")
					scanner.Scan()
					searchMode = false
				}
			} else {
				searchMode = false
			}
			continue

		case strings.ToLower(input) == "/back" && searchMode:
			searchMode = false
			searchResults = nil
			continue

		case strings.ToLower(input) == "/help":
			displayHelp()
			fmt.Print("Press Enter to continue...")
			scanner.Scan()
			continue
		}

		idx, err := strconv.Atoi(input)
		if err != nil || idx < 1 {
			fmt.Printf("%sInvalid input. Please try again.%s\n",
				ErrorColor, ColorReset)
			fmt.Print("Press Enter to continue...")
			scanner.Scan()
			continue
		}

		if searchMode {
			if idx > len(searchResults) {
				fmt.Printf("%sInvalid result number.%s\n", ErrorColor, ColorReset)
				fmt.Print("Press Enter to continue...")
				scanner.Scan()
				continue
			}

			result := searchResults[idx-1]
			conv, exists := loader.GetConversation(result.ConversationID)
			if !exists {
				fmt.Printf("%sConversation not found.%s\n", ErrorColor, ColorReset)
				continue
			}

			displayConversationWithHighlight(conv, result.MessageIndex)
			searchMode = false

		} else {
			if idx > len(currentList) {
				fmt.Printf("%sInvalid conversation number.%s\n", ErrorColor, ColorReset)
				fmt.Print("Press Enter to continue...")
				scanner.Scan()
				continue
			}

			conv := currentList[idx-1]
			displayConversation(conv)
		}

		fmt.Print("\nPress Enter to continue...")
		scanner.Scan()
	}
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func displayHeader() {
	fmt.Printf("%sChat Viewer - DeepSeek Conversation Manager%s\n",
		TitleColor, ColorReset)
	fmt.Printf("%s%s%s\n",
		ColorCyan,
		strings.Repeat("─", 80),
		ColorReset)
}

func displayConversationList(conversations []*Conversation) {
	totalConvs := len(conversations)
	fmt.Printf("Available conversations (%d):\n", totalConvs)
	fmt.Printf("%s%s%s\n",
		ColorCyan,
		strings.Repeat("─", 80),
		ColorReset)

	if totalConvs == 0 {
		fmt.Printf("%sNo conversations found.%s\n", ColorYellow, ColorReset)
		return
	}

	for i, conv := range conversations {
		dateStr := conv.UpdatedAt.Format("2006-01-02 15:04")
		messageCount := len(conv.LinearizedMessages)

		var dateColor string
		hoursAgo := time.Since(conv.UpdatedAt).Hours()
		if hoursAgo < 24 {
			dateColor = ColorBrightGreen
		} else if hoursAgo < 168 {
			dateColor = ColorGreen
		} else if hoursAgo < 720 {
			dateColor = ColorYellow
		} else {
			dateColor = ColorGray
		}

		groupLetter := getFirstLetter(conv.Title)

		if i == 0 || strings.ToUpper(getFirstLetter(conversations[i-1].Title)) != groupLetter {
			fmt.Printf("\n%s[%s]%s\n", StyleBold+ColorBrightCyan, groupLetter, ColorReset)
		}

		fmt.Printf("%s%3d.%s %s%s%s\n", ColorBrightWhite, i+1, ColorReset, StyleBold+ColorWhite, conv.Title, ColorReset)

		fmt.Printf(">>%sID:%s %s | %sUpdated:%s %s%s%s | %sMessages:%s %s%s%d%s\n",
			ColorGray, ColorReset, IDColor, conv.ID[:8], ColorGray, ColorReset, dateColor, dateStr, ColorReset, ColorGray, ColorReset, MetaColor, messageCount, ColorReset)
	}

	fmt.Printf("%s%s%s\n", ColorCyan, strings.Repeat("─", 80), ColorReset)
}

func displaySearchResults(results []SearchResult) {
	fmt.Printf("%sSearch Results (%d matches):%s\n", StyleBold+ColorBrightCyan, len(results), ColorReset)
	fmt.Printf("%s%s%s\n", ColorCyan, strings.Repeat("─", 80), ColorReset)

	if len(results) == 0 {
		fmt.Printf("%sNo results found.%s\n", ColorYellow, ColorReset)
		return
	}

	for i, result := range results {
		if result.MessageIndex == -1 {
			fmt.Printf("%s%3d.%s %s%s%s\n", ColorBrightWhite, i+1, ColorReset, StyleBold+ColorBrightGreen, result.ConversationTitle, ColorReset)
			fmt.Printf("     %s📁 Title Match%s\n", ColorBrightGreen, ColorReset)
		} else {
			var roleEmoji, roleColor string
			switch result.Role {
			case "user":
				roleEmoji = "👤"
				roleColor = UserColor
			case "response":
				roleEmoji = "🤖"
				roleColor = AssistantColor
			case "thinking":
				roleEmoji = "💭"
				roleColor = ThinkingColor
			default:
				roleEmoji = "•"
				roleColor = SystemColor
			}

			fmt.Printf("%s%3d.%s %s%s%s\n", ColorBrightWhite, i+1, ColorReset, StyleBold+ColorWhite, result.ConversationTitle, ColorReset)
			fmt.Printf("     %s%s %s[%s]%s | %sMessage %d%s | %s%s%s\n",
				roleColor, roleEmoji, roleColor, result.Role, ColorReset, ColorGray, result.MessageIndex+1, ColorReset, ColorGray, result.Timestamp, ColorReset)
			fmt.Printf("     %s%s%s\n", ColorGray, result.MatchedText, ColorReset)
		}

		if i < len(results)-1 {
			fmt.Printf("%s%s%s\n", ColorGray, strings.Repeat("·", 60), ColorReset)
		}
	}

	fmt.Printf("%s%s%s\n", ColorCyan, strings.Repeat("─", 80), ColorReset)
}

func displayConversationWithHighlight(conv *Conversation, highlightIndex int) {
	displayConversation(conv)

	if highlightIndex >= 0 && highlightIndex < len(conv.LinearizedMessages) {
		fmt.Printf("\n%s🔍 Search match found in message %d%s\n", StyleBold+ColorBrightYellow, highlightIndex+1, ColorReset)
	}
}

func displayHelp() {
	clearScreen()
	fmt.Printf("%sChat Viewer - Help%s\n", TitleColor, ColorReset)
	fmt.Printf("%s%s%s\n", ColorCyan, strings.Repeat("═", 80), ColorReset)

	commands := []struct {
		cmd, description string
	}{
		{"<number>", "Select conversation by number"},
		{"/s", "Search in conversations (title and content)"},
		{"/back", "Return to conversation list from search"},
		{"/q", "Quit the application"},
		{"/help", "Show this help message"},
	}

	for _, cmd := range commands {
		fmt.Printf("%s%-10s%s %s\n", StyleBold+ColorBrightCyan, cmd.cmd, ColorReset, cmd.description)
	}

	fmt.Printf("\n%sNavigation:%s\n", StyleBold+ColorWhite, ColorReset)
	fmt.Printf("• Conversations are sorted alphabetically\n")
	fmt.Printf("• Recent conversations (<24h) show in %sgreen%s\n", ColorBrightGreen, ColorReset)
	fmt.Printf("• Older conversations show in %syellow/gray%s\n", ColorYellow, ColorReset)
	fmt.Printf("• Search highlights matches in %syellow%s\n", ColorBrightYellow, ColorReset)

	fmt.Printf("\n%s%s%s\n", ColorCyan, strings.Repeat("═", 80), ColorReset)
}
