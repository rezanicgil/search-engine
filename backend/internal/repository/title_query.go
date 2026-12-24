// title_query.go - Turns the text a visitor typed into SQL conditions on the title
package repository

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Quotes, brackets and sentence punctuation around a word are not part of it.
// "+", "#", "%", "." and "-" stay, because "C++", "C#", "100%" and ".NET" need them.
const surroundingPunctuation = "\"'“”‘’()[]{}<>,;:!?*~"

// InnoDB leaves these words out of its full-text index. This is its default list
// (INFORMATION_SCHEMA.INNODB_FT_DEFAULT_STOPWORD) without the one and two letter words.
var unindexedWords = map[string]bool{
	"about": true, "are": true, "com": true, "for": true, "from": true, "how": true,
	"that": true, "the": true, "this": true, "und": true, "was": true, "what": true,
	"when": true, "where": true, "who": true, "will": true, "with": true, "www": true,
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// titleConditions returns conditions that hold when the title contains every word.
//
// Plain words use the full-text index and also match the start of a longer word.
// MySQL reads signs such as + and " as search operators, so a word with a sign is
// matched as plain text instead. So is a word that the index does not contain.
func titleConditions(query string, minFullTextLength int) ([]string, []interface{}) {
	var indexed, conditions []string
	var args []interface{}

	for _, word := range strings.Fields(query) {
		if trimmed := strings.Trim(word, surroundingPunctuation); trimmed != "" {
			word = trimmed
		}
		if isPlainWord(word) && utf8.RuneCountInString(word) >= minFullTextLength && !unindexedWords[strings.ToLower(word)] {
			indexed = append(indexed, "+"+word+"*")
			continue
		}
		conditions = append(conditions, "title LIKE ?")
		args = append(args, "%"+likeEscaper.Replace(word)+"%")
	}

	if len(indexed) > 0 {
		conditions = append(conditions, "MATCH(title) AGAINST(? IN BOOLEAN MODE)")
		args = append(args, strings.Join(indexed, " "))
	}
	return conditions, args
}

func isPlainWord(word string) bool {
	for _, r := range word {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
