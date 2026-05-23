type PrefixTree struct {
	root *Node
}

type Node struct {
	isEnd bool
	val byte
	childs []*Node
}

func Constructor() PrefixTree {
    root := &Node{isEnd: false, childs: make([]*Node, 26)}
	return PrefixTree{root: root}
}

func (this *PrefixTree) Insert(word string) {
	node := this.root
	for i := 0; i < len(word); i++ {
		pos := int(word[i] - 'a')

		if node.childs[pos] == nil {
			node.childs[pos] = &Node{isEnd: false, val: word[i], childs: make([]*Node, 26)}
		}

		node = node.childs[pos]

	}
	node.isEnd = true
}

func (this *PrefixTree) Search(word string) bool {
	node := this.root
	for i := 0; i < len(word); i++ {
		pos := int(word[i] - 'a')

		node = node.childs[pos]
		if node == nil {return false}
	}
	return node.isEnd
}

func (this *PrefixTree) StartsWith(prefix string) bool {
	node := this.root
	for i := 0; i < len(prefix); i++ {
		pos := int(prefix[i] - 'a')

		node = node.childs[pos]
		if node == nil {return false}
	}
	return true // If the last char is still valid, means it got propagated by a word, enceforth : a word exist
}
