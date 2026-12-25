package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSymmetric(root *TreeNode) bool {
	if root == nil {
		return true
	}

	return isMirror(root.Left, root.Right)
}

func isMirror(left, right *TreeNode) bool {
	if left == nil || right == nil {
		return left == right
	}

	if left.Val != right.Val {
		return false
	}

	return isMirror(left.Left, right.Right) &&
		isMirror(left.Right, right.Left)
}

//func main() {
//	root := &TreeNode{
//		Val: 1,
//		Left: &TreeNode{
//			Val:   2,
//			Left:  &TreeNode{Val: 3},
//			Right: &TreeNode{Val: 4},
//		},
//		Right: &TreeNode{
//			Val:   2,
//			Left:  &TreeNode{Val: 4},
//			Right: &TreeNode{Val: 3},
//		},
//	}
//
//	fmt.Println(isSymmetric(root))
//}
