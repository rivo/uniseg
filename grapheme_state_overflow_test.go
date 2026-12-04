package uniseg

import "testing"

// A control rune's property must not leak into the grapheme state's
// grInCBLinkerExtend bit (bit 4). The property is stored starting at bit 4,
// so odd properties such as prCR/prControl currently look like an active
// IndInCB state on the next call and glue the following consonant.
func TestGraphemeStateControlDoesNotGlueNextConsonant(t *testing.T) {
	s := "a\tक"
	state := -1
	var clusters []string
	for len(s) > 0 {
		var c string
		c, s, _, state = FirstGraphemeClusterInString(s, state)
		clusters = append(clusters, c)
	}
	want := []string{"a", "\t", "क"}
	if len(clusters) != len(want) {
		t.Fatalf("clusters = %q, want %q", clusters, want)
	}
	for i := range want {
		if clusters[i] != want[i] {
			t.Fatalf("clusters = %q, want %q", clusters, want)
		}
	}
}
