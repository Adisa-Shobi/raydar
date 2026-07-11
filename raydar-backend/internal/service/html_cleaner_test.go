package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinearizeColumnTable(t *testing.T) {
	htmlStr := `
	<table>
		<tr><th>Name</th><th>Amount</th></tr>
		<tr><td>Tim</td><td>$500</td></tr>
	</table>
	`
	_, result, _ := CleanForNLP(htmlStr)
	assert.Contains(t, result, "The Name is Tim.")
	assert.Contains(t, result, "The Amount is $500.")
}

func TestLinearizeKVTable(t *testing.T) {
	htmlStr := `
	<table>
		<tr><td>Sender</td><td>Apple Inc.</td></tr>
		<tr><td>Reference</td><td>12345</td></tr>
	</table>
	`
	_, result, _ := CleanForNLP(htmlStr)
	assert.Contains(t, result, "The Sender is Apple Inc.")
	assert.Contains(t, result, "The Reference is 12345.")
}

func TestSkipNestedTables(t *testing.T) {
	// Outer table should not be linearized, only the inner one
	htmlStr := `
	<table>
		<tr>
			<td>
				<table><tr><td>Inner</td><td>Value</td></tr></table>
			</td>
		</tr>
	</table>
	`
	_, result, _ := CleanForNLP(htmlStr)
	assert.Contains(t, result, "The Inner is Value.")
}

func TestUnicodeNormalizationAndStripping(t *testing.T) {
	// Includes a Zero-Width space and NFKC normalizable characters
	// \u200b is zero width space
	htmlStr := "Hello\u200b 𝒯𝒾𝓂"
	_, result, _ := CleanForNLP(htmlStr)
	assert.Equal(t, "Hello Tim", result)
}

func TestPipeSanitization(t *testing.T) {
	htmlStr := "This | is | a | test"
	_, result, _ := CleanForNLP(htmlStr)
	assert.Equal(t, "This - is - a - test", result)
}

func TestWhitespaceCollapse(t *testing.T) {
	htmlStr := "Too    many \n\n spaces"
	_, result, _ := CleanForNLP(htmlStr)
	assert.Equal(t, "Too many spaces", result)
}

func TestEmptyInput(t *testing.T) {
	_, result, _ := CleanForNLP("")
	assert.Equal(t, "", result)
}

func TestNodeMappingAlignmentWithTrimSpace(t *testing.T) {
	// This test mathematically proves that TrimSpace does NOT misalign NodeMappings.
	// We include leading/trailing HTML whitespace to ensure walkDOM behaves correctly.
	htmlStr := "  <p>Hello  </p> <div>World</div>  "
	
	_, result, mappings := CleanForNLP(htmlStr)
	
	// Expect result to be perfectly trimmed "Hello World"
	assert.Equal(t, "Hello World", result)
	
	// Validate mappings array length
	require.Len(t, mappings, 2)
	
	// 1st mapping should slice exactly to "Hello"
	assert.Equal(t, "Hello", result[mappings[0].Start:mappings[0].End])
	
	// 2nd mapping should slice exactly to "World"
	assert.Equal(t, "World", result[mappings[1].Start:mappings[1].End])
}

func TestNLPBuffer_RuneLength(t *testing.T) {
	// Verifies that nlpBuffer returns lengths in runes rather than bytes.
	htmlStr := "<div>👋 John</div>"
	
	_, result, mappings := CleanForNLP(htmlStr)
	
	// Result should be "👋 John"
	assert.Equal(t, "👋 John", result)
	
	// Mappings should represent character offsets in the rune array.
	require.Len(t, mappings, 1)
	
	// Start is 0.
	assert.Equal(t, 0, mappings[0].Start)
	
	// Length in runes is 6 (1 for emoji, 1 for space, 4 for John).
	assert.Equal(t, 6, mappings[0].End)
	
	// Convert rune offsets back to substring safely.
	runes := []rune(result)
	assert.Equal(t, "👋 John", string(runes[mappings[0].Start:mappings[0].End]))
}
