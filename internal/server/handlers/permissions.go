package handlers

func canEditPost(postUserID *int64, isAuthenticated bool, authUserID int64) bool {
	if !isAuthenticated || postUserID == nil {
		return false
	}

	return *postUserID == authUserID
}
