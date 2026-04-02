package handlers

func canEditPost(postUserID *int64, isAuthenticated bool, authUserID int64) bool {
	if !isAuthenticated || postUserID == nil {
		return false
	}

	return *postUserID == authUserID
}

func canEditProfile(userID *int64, isAuthenticated bool, authUserID int64) bool {
	if !isAuthenticated || userID == nil {
		return false
	}

	return *userID == authUserID
}
