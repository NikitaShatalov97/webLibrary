package models

type Book struct {
	BookId   int64  `json:"id"`
	Title    string `json:"title"`
	Pages    int    `json:"pages"`
	Year     string `json:"year"`
	AuthorId int64  `json:"author_id"`
	Author   Author `json:"author"`
}

type Author struct {
	AuthorId int64  `json:"author_id"`
	Name     string `json:"author_name"`
}
