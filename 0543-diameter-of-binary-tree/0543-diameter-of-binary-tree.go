/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

var maxLength int = 0
func diameterOfBinaryTree(root *TreeNode) int {
    if root == nil {
        return 0
    }
    left := 0
    right := 0
    if root.Left != nil {
        left = getMaxDepth(root.Left)
    }
    if root.Right != nil {
        right = getMaxDepth(root.Right)
    }
    curr := left + right 
    leftMax := diameterOfBinaryTree(root.Left)
    rightMax := diameterOfBinaryTree(root.Right)
    return max(curr, leftMax, rightMax) // - 1
}

func getMaxDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    leftDepth := getMaxDepth(root.Left)
    rightDepth := getMaxDepth(root.Right)
    return 1 + max(leftDepth, rightDepth)
}