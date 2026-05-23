/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
	if head == nil {return nil}
    ref := make(map[*Node]*Node)
	head2 := &Node{Val: head.Val}
	ref[head] = head2
	dfs(head, ref)
	return head2
}

func dfs(curr *Node, ref map[*Node]*Node) {
	if curr.Next != nil {
		if _, ok := ref[curr.Next]; !ok {
			next := curr.Next
			node := &Node{Val: next.Val}
			ref[next] = node
		}
		ref[curr].Next = ref[curr.Next]
	}
	if curr.Random != nil {
		if _, ok := ref[curr.Random]; !ok {
			random := curr.Random
			node := &Node{Val: random.Val}
			ref[random] = node
		}
		ref[curr].Random = ref[curr.Random]
	}
	if curr.Next == nil {return}
	dfs(curr.Next, ref)
}