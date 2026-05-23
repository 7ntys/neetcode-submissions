/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

type Codec struct {
	b strings.Builder
}

func Constructor() Codec {
	var b strings.Builder
	return Codec{b: b}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	this.dfs(root)
	s := this.b.String()
	return s[1:]
}

func (this *Codec) dfs(node *TreeNode) {
	if node == nil {
		this.b.WriteString(",nil")
		return
	}
	s := fmt.Sprintf(",%d", node.Val)
	this.b.WriteString(s)
	this.dfs(node.Left)
	this.dfs(node.Right)
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
    values := strings.Split(data, ",")
	i := 0
	head := this.construct(values, &i)
	return head
}

func (this *Codec) construct(data []string, i *int) *TreeNode {
	if *i == len(data) {return nil}
	if data[*i] == "nil" {
		*i++
		return nil
	}
	val, _ := strconv.Atoi(data[*i])
	node := &TreeNode{Val: val}
	*i++
	node.Left = this.construct(data, i)
	node.Right = this.construct(data, i)
	return node
}
