package likes

// ButtonVM is one like button ready to render. ActionPath and LabelKey
// describe the action the next click performs, not the current state.
type ButtonVM struct {
	PostID     string
	Liked      bool
	Count      int
	ActionPath string // "/posts/{id}/like" or "/posts/{id}/unlike"
	LabelKey   string // "like.add" or "like.remove"
}

// NewButtonVM builds the button state from the post id, the liked flag and
// the like count.
func NewButtonVM(postID string, liked bool, count int) ButtonVM {
	vm := ButtonVM{
		PostID:     postID,
		Liked:      liked,
		Count:      count,
		ActionPath: "/posts/" + postID + "/like",
		LabelKey:   "like.add",
	}
	if liked {
		vm.ActionPath = "/posts/" + postID + "/unlike"
		vm.LabelKey = "like.remove"
	}
	return vm
}

// ValidID reports whether id has the 8-4-4-4-12 hexadecimal UUID shape, in
// either letter case.
func ValidID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !isHex(c) {
				return false
			}
		}
	}
	return true
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}
