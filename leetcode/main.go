package main

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	}

	if p.Val != q.Val {
		return false
	}

	return (isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right))

	// left := false
	// right := false

	// for nodeP := p; nodeP != nil; nodeP = nodeP.Left {
	//     for nodeQ := q; nodeQ != nil; nodeQ = nodeQ.Left {
	//         if nodeP.Val == nodeQ.Val {
	//             left = true
	//         }
	//     }
	// }

	// for nodeP := p; nodeP != nil; nodeP = nodeP.Right {
	//     for nodeQ := q; nodeQ != nil; nodeQ = nodeQ.Right {
	//         if nodeP.Val == nodeQ.Val {
	//             right = true
	//         }
	//     }
	// }

	// if left && right {
	//     return true
	// }

	// return false
}
