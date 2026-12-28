/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

var maxDiameter int
func diameterOfBinaryTree(root *TreeNode) int {
    maxDiameter = 0
    getMaxDepth(root)
    return maxDiameter
}

func getMaxDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    leftDepth := getMaxDepth(root.Left)
    rightDepth := getMaxDepth(root.Right)
    maxDiameter = max(maxDiameter, leftDepth + rightDepth)
    return 1 + max(leftDepth, rightDepth)
}