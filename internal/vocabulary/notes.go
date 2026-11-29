package vocabulary

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const referencesMarker = "--- References ---"

var referenceNumber = regexp.MustCompile(`\\?\[([0-9]+)\]`)
var referenceHostLabel = regexp.MustCompile(`^[\p{L}\p{N}](?:[\p{L}\p{N}-]*[\p{L}\p{N}])?$`)

type noteReference struct {
	title, address, host, detail string
}

func parseNoteReferences(notes string) (string, []noteReference, error) {
	normalized := strings.ReplaceAll(strings.ReplaceAll(notes, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")
	marker := -1
	for i, line := range lines {
		if line != referencesMarker {
			continue
		}
		if marker >= 0 {
			return "", nil, errors.New("duplicate References marker")
		}
		marker = i
	}
	if marker < 0 {
		return notes, nil, nil
	}
	if marker < 2 || lines[marker-1] != "" {
		return "", nil, errors.New("References must follow the Notes body and a blank line")
	}
	body := strings.Join(lines[:marker-1], "\n")
	recordLines := strings.Split(strings.TrimRight(strings.Join(lines[marker+1:], "\n"), "\n"), "\n")
	references := make([]noteReference, 0, len(recordLines))
	addresses := make(map[string]bool)
	for i, line := range recordLines {
		number := i + 1
		prefix := "[" + strconv.Itoa(number) + "] "
		if !strings.HasPrefix(line, prefix) {
			return "", nil, fmt.Errorf("expected References record [%d]", number)
		}
		parts := strings.Split(strings.TrimPrefix(line, prefix), " | ")
		if len(parts) < 2 || len(parts) > 3 || strings.TrimSpace(parts[0]) == "" {
			return "", nil, fmt.Errorf("reference [%d]: expected a title and URL, with optional details", number)
		}
		title, address := strings.TrimSpace(parts[0]), parts[1]
		link, err := url.Parse(address)
		if err != nil || (link.Scheme != "http" && link.Scheme != "https") || !validReferenceHost(link.Hostname()) || link.User != nil ||
			strings.ContainsAny(address, `<>"\|`) || strings.ContainsFunc(address, unicode.IsSpace) {
			return "", nil, fmt.Errorf("reference [%d]: expected an absolute HTTP(S) URL with a hostname", number)
		}
		if port := link.Port(); port != "" {
			if _, err := strconv.ParseUint(port, 10, 16); err != nil {
				return "", nil, fmt.Errorf("reference [%d]: URL port must be between 0 and 65535", number)
			}
		}
		if addresses[address] {
			return "", nil, fmt.Errorf("reference [%d]: duplicate URL; reuse its existing number", number)
		}
		addresses[address] = true
		ref := noteReference{title: title, address: address, host: link.Hostname()}
		if len(parts) == 3 {
			ref.detail = strings.TrimSpace(parts[2])
			if ref.detail == "" {
				return "", nil, fmt.Errorf("reference [%d]: omit unused details", number)
			}
		}
		references = append(references, ref)
	}

	seen := make(map[int]bool)
	for _, match := range referenceNumber.FindAllStringSubmatch(body, -1) {
		if strings.HasPrefix(match[0], "\\") {
			continue
		}
		number, err := strconv.Atoi(match[1])
		if err != nil || number == 0 || strconv.Itoa(number) != match[1] || number > len(references) {
			return "", nil, fmt.Errorf("Notes citation %s has no References record", match[0])
		}
		if !seen[number] && number != len(seen)+1 {
			return "", nil, fmt.Errorf("first use of Notes citation %s is out of order", match[0])
		}
		seen[number] = true
	}
	if len(seen) != len(references) {
		return "", nil, fmt.Errorf("reference [%d] has no Notes citation", len(seen)+1)
	}
	body = referenceNumber.ReplaceAllStringFunc(body, func(number string) string {
		return strings.TrimPrefix(number, "\\")
	})
	return body, references, nil
}

func validReferenceHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if !referenceHostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func renderNotes(notes string) (string, error) {
	body, references, err := parseNoteReferences(notes)
	if err != nil {
		return "", err
	}
	if len(references) == 0 {
		return displayText(body), nil
	}
	var result strings.Builder
	result.WriteString(displayText(body))
	result.WriteString(`<div class="note-references"><strong>References</strong><ol>`)
	for _, ref := range references {
		result.WriteString(`<li><a href="`)
		result.WriteString(displayText(ref.address))
		result.WriteString(`">`)
		result.WriteString(displayText(ref.title))
		result.WriteString(`</a> · `)
		result.WriteString(displayText(ref.host))
		if ref.detail != "" {
			result.WriteString("<br>")
			result.WriteString(displayText(ref.detail))
		}
		result.WriteString("</li>")
	}
	result.WriteString("</ol></div>")
	return result.String(), nil
}
