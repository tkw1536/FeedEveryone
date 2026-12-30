//spellchecker:words sort
package sort_test

//spellchecker:words feedeveryone internal sort
import (
	"cmp"
	"fmt"

	"go.tkw01536.de/feedeveryone/internal/sort"
)

func ExampleSortedKeysOf_withSort() {
	m := map[string]int{"banana": 1, "apple": 2, "cherry": 3}
	keys := sort.SortedKeysOf(m, cmp.Compare[string])
	fmt.Println(keys)
	// Output: [apple banana cherry]
}

func ExampleSortedKeysOf_withoutSort() {
	m := map[string]int{"only": 1}
	keys := sort.SortedKeysOf(m, nil)
	fmt.Println(keys)
	// Output: [only]
}
