/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
    res := 0
	dfs(root, &res)
	return res - 1
}

func dfs(node *TreeNode, res *int) int {
	if node == nil {return 0}

	heightLeft := dfs(node.Left, res)
	heightRight := dfs(node.Right, res)

	*res = max(*res, heightLeft + heightRight + 1)
	return max(heightLeft, heightRight) + 1
}

