package view

var adjectives = []string{"pretty", "large", "big", "small", "tall", "short", "long", "handsome", "plain", "quaint", "clean", "elegant", "easy", "angry", "crazy", "helpful", "mushy", "odd", "unsightly", "adorable", "important", "inexpensive", "cheap", "expensive", "fancy"}
var colours = []string{"red", "yellow", "blue", "green", "pink", "brown", "purple", "brown", "white", "black", "orange"}
var nouns = []string{"table", "chair", "house", "bbq", "desk", "car", "pony", "cookie", "sandwich", "burger", "pizza", "mouse", "keyboard"}

type Row struct {
	ID    int
	Label string
}

// label is derived from the id so that every implementation renders the same
// text without a random number generator (math/rand does not run in the browser).
func label(id int) string {
	return adjectives[(id*7)%len(adjectives)] + " " + colours[(id*13)%len(colours)] + " " + nouns[(id*31)%len(nouns)]
}

func BuildRows(start int, n int) []Row {
	rows := make([]Row, n)
	for i := 0; i < n; i++ {
		rows[i] = Row{ID: start + i, Label: label(start + i)}
	}
	return rows
}
