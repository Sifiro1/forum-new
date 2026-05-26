package database

import "database/sql"

// GetPostLikesCount returns the number of likes and dislikes for a post
func GetPostLikesCount(db *sql.DB, postID int) (int, int, error) {
	var likes, dislikes int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 1", postID,
	).Scan(&likes); err != nil {
		return 0, 0, err
	}

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 0", postID,
	).Scan(&dislikes); err != nil {
		return 0, 0, err
	}

	return likes, dislikes, nil
}

// GetPostLikesDislikesCount is an alias for GetPostLikesCount
func GetPostLikesDislikesCount(db *sql.DB, postID int) (int, int, error) {
	return GetPostLikesCount(db, postID)
}
