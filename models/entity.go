package models

type Book struct {
	BookId int64  `json:"id"`
	Title  string `json:"title"`
	Pages  int    `json:"pages"`
	Year   string `json:"year"`
	Author Author `json:"author"`
}

type Author struct {
	AuthorId int64  `json:"author_id"`
	Name     string `json:"author_name"`
}

type BookResponse struct {
	// Title      string `json:"title"`
	// Pages      int    `json:"pages"`
	// Year       string `json:"year"`
	// AuthorId   int64  `json:"author_id"`
	// AuthorName string `json:"name"`

	Title      string `db:"title"`
	Pages      int    `db:"pages"`
	Year       string `db:"year"`
	AuthorId   int64  `db:"author_id"` // <--- ТЕГ ОБЯЗАТЕЛЕН
	AuthorName string `db:"name"`
}
