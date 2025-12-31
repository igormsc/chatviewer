package main

import "strings"

func LinearizeConversation(conv *Conversation) []LinearizedMessage {
	if conv == nil || conv.Mapping == nil {
		return nil
	}

	root, exists := conv.Mapping["root"]
	if !exists {
		return nil
	}

	var linearized []LinearizedMessage
	currentID := ""
	if len(root.Children) > 0 {
		currentID = root.Children[0]
	}

	for currentID != "" {
		node, exists := conv.Mapping[currentID]
		if !exists {
			break
		}

		if node.Message != nil {
			linearized = append(linearized, convertMessageToLinear(node.Message))
		}

		if len(node.Children) > 0 {
			currentID = node.Children[0]
		} else {
			currentID = ""
		}
	}

	return linearized
}

func convertMessageToLinear(msg *Message) LinearizedMessage {
	if msg == nil {
		return LinearizedMessage{}
	}

	role := "unknown"
	if len(msg.Fragments) > 0 {
		switch msg.Fragments[0].Type {
		case "REQUEST":
			role = "user"
		case "RESPONSE":
			role = "response"
		case "THINK":
			role = "thinking"
		}
	}

	var contentBuilder strings.Builder
	for _, frag := range msg.Fragments {
		contentBuilder.WriteString(frag.Content)
		contentBuilder.WriteString("\n")
	}

	return LinearizedMessage{
		Role:      role,
		Model:     msg.Model,
		Timestamp: msg.InsertedAt,
		Fragments: msg.Fragments,
	}
}
