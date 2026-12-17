package likes_test

import (
	"strings"
	"testing"

	"devkurt/front-end/src/modules/likes"
)

func TestValidID_AcceptsLowerAndUpperCaseUUID(t *testing.T) {
	for name, id := range map[string]string{
		"lower": "7b0c1c52-0000-4000-8000-00000000abcd",
		"upper": "7B0C1C52-0000-4000-8000-00000000ABCD",
		"mixed": "7b0C1c52-0000-4000-8000-00000000aBcD",
	} {
		t.Run(name, func(t *testing.T) {
			if !likes.ValidID(id) {
				t.Fatalf("ValidID(%q) = false, want true", id)
			}
		})
	}
}

func TestValidID_RejectsNearMisses(t *testing.T) {
	const ok = "7b0c1c52-0000-4000-8000-000000000001"
	for name, id := range map[string]string{
		"empty":           "",
		"35 chars":        ok[:35],
		"37 chars":        ok + "0",
		"non hex digit":   "7b0c1c52-0000-4000-8000-00000000000g",
		"no dashes":       strings.ReplaceAll(ok, "-", ""),
		"dash misplaced":  "7b0c1c520-000-4000-8000-000000000001",
		"trailing nl":     ok + "\n",
		"leading space":   " " + ok,
		"trailing space":  ok + " ",
		"wrong separator": strings.ReplaceAll(ok, "-", "_"),
	} {
		t.Run(name, func(t *testing.T) {
			if likes.ValidID(id) {
				t.Fatalf("ValidID(%q) = true, want false", id)
			}
		})
	}
}

func TestNewButtonVM_NotLikedOffersLike(t *testing.T) {
	vm := likes.NewButtonVM(postID, false, 4)
	if vm.ActionPath != "/posts/"+postID+"/like" {
		t.Fatalf("ActionPath = %q, want /posts/%s/like", vm.ActionPath, postID)
	}
	if vm.LabelKey != "like.add" {
		t.Fatalf("LabelKey = %q, want like.add", vm.LabelKey)
	}
}

func TestNewButtonVM_LikedOffersUnlike(t *testing.T) {
	vm := likes.NewButtonVM(postID, true, 4)
	if vm.ActionPath != "/posts/"+postID+"/unlike" {
		t.Fatalf("ActionPath = %q, want /posts/%s/unlike", vm.ActionPath, postID)
	}
	if vm.LabelKey != "like.remove" {
		t.Fatalf("LabelKey = %q, want like.remove", vm.LabelKey)
	}
}

func TestNewButtonVM_CopiesPostIDLikedAndCount(t *testing.T) {
	for _, liked := range []bool{false, true} {
		vm := likes.NewButtonVM(postID, liked, 42)
		if vm.PostID != postID || vm.Liked != liked || vm.Count != 42 {
			t.Fatalf("NewButtonVM(%q, %v, 42) = %+v, want PostID, Liked and Count copied", postID, liked, vm)
		}
	}
}
