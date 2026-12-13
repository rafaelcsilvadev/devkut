// Package model holds the types of the likes module.
package model

// LikeState is what a viewer sees about the likes of one post.
type LikeState struct {
	LikeCount int
	LikedByMe bool
}
