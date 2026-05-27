package main

import (
    "database/sql"
    "encoding/json"
    "errors"
    "log/slog"
    "net/http"
    "os"
    "strconv"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/google/uuid"
    "github.com/joho/godotenv"
    _ "modernc.org/sqlite"
)

type Config struct {
    Port   string
    DBPath string
}

func LoadConfig() *Config {
    _ = godotenv.Load()

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./library.db"
    }

    return &Config{
        Port:   port,
        DBPath: dbPath,
    }
}

type Book struct {
    ID     string `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
    ISBN   string `json:"isbn"`
    Year   int    `json:"year"`
    Status string `json:"status"`
}

type User struct {
    ID              string    `json:"id"`
    Name            string    `json:"name"`
    Email           string    `json:"email"`
    RegistrationDate time.Time `json:"registration_date"`
}

type Issue struct {
    ID         int64       `json:"id"`
    BookID     string      `json:"book_id"`
    UserID     string      `json:"user_id"`
    IssueDate  time.Time   `json:"issue_date"`
    DueDate    time.Time   `json:"due_date"`
    ReturnDate sql.NullTime `json:"return_date,omitempty"`
}

type CreateBookRequest struct {
    Title  string `json:"title"`
    Author string `json:"author"`
    ISBN   string `json:"isbn"`
    Year   int    `json:"year"`
}

type UpdateBookRequest struct {
    Title  string `json:"title"`
    Author string `json:"author"`
    ISBN   string `json:"isbn"`
    Year   int    `json:"year"`
}

type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

type IssueBookRequest struct {
    BookID string `json:"book_id"`
    UserID string `json:"user_id"`
}

type ReturnBookRequest struct {
    BookID string `json:"book_id"`
    UserID string `json:"user_id"`
}

type BookRepo struct {
    db *sql.DB
}

func NewBookRepo(db *sql.DB) *BookRepo {
    return &BookRepo{db: db}
}

func (r *BookRepo) Create(book *Book) error {
    query := `INSERT INTO books (id, title, author, isbn, year, status) VALUES (?, ?, ?, ?, ?, ?)`
    _, err := r.db.Exec(query, book.ID, book.Title, book.Author, book.ISBN, book.Year, book.Status)
    return err
}

func (r *BookRepo) GetAll(limit, offset int, author, status string) ([]Book, error) {
    query := `SELECT id, title, author, isbn, year, status FROM books WHERE 1=1`
    args := []interface{}{}
    if author != "" {
        query += " AND author = ?"
        args = append(args, author)
    }
    if status != "" {
        query += " AND status = ?"
        args = append(args, status)
    }
    query += " ORDER BY title LIMIT ? OFFSET ?"
    args = append(args, limit, offset)

    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    books := []Book{}
    for rows.Next() {
        var b Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
            return nil, err
        }
        books = append(books, b)
    }
    return books, nil
}

func (r *BookRepo) GetByID(id string) (*Book, error) {
    query := `SELECT id, title, author, isbn, year, status FROM books WHERE id = ?`
    row := r.db.QueryRow(query, id)
    var b Book
    err := row.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &b, err
}

func (r *BookRepo) Update(id string, book *Book) error {
    query := `UPDATE books SET title = ?, author = ?, isbn = ?, year = ? WHERE id = ?`
    _, err := r.db.Exec(query, book.Title, book.Author, book.ISBN, book.Year, id)
    return err
}

func (r *BookRepo) UpdateStatus(id, status string) error {
    query := `UPDATE books SET status = ? WHERE id = ?`
    _, err := r.db.Exec(query, status, id)
    return err
}

type UserRepo struct {
    db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
    return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *User) error {
    query := `INSERT INTO users (id, name, email, registration_date) VALUES (?, ?, ?, ?)`
    _, err := r.db.Exec(query, user.ID, user.Name, user.Email, user.RegistrationDate)
    return err
}

func (r *UserRepo) GetByID(id string) (*User, error) {
    query := `SELECT id, name, email, registration_date FROM users WHERE id = ?`
    row := r.db.QueryRow(query, id)
    var u User
    err := row.Scan(&u.ID, &u.Name, &u.Email, &u.RegistrationDate)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &u, err
}

type IssueRepo struct {
    db *sql.DB
}

func NewIssueRepo(db *sql.DB) *IssueRepo {
    return &IssueRepo{db: db}
}

func (r *IssueRepo) Create(issue *Issue) error {
    query := `INSERT INTO issues (book_id, user_id, issue_date, due_date) VALUES (?, ?, ?, ?)`
    result, err := r.db.Exec(query, issue.BookID, issue.UserID, issue.IssueDate, issue.DueDate)
    if err != nil {
        return err
    }
    id, _ := result.LastInsertId()
    issue.ID = id
    return nil
}

func (r *IssueRepo) GetActiveIssue(bookID, userID string) (*Issue, error) {
    query := `SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues 
              WHERE book_id = ? AND user_id = ? AND return_date IS NULL`
    row := r.db.QueryRow(query, bookID, userID)
    var i Issue
    err := row.Scan(&i.ID, &i.BookID, &i.UserID, &i.IssueDate, &i.DueDate, &i.ReturnDate)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &i, err
}

func (r *IssueRepo) UpdateReturnDate(id int64, returnDate time.Time) error {
    query := `UPDATE issues SET return_date = ? WHERE id = ?`
    _, err := r.db.Exec(query, returnDate, id)
    return err
}

func (r *IssueRepo) GetBooksByUser(userID string) ([]Book, error) {
    query := `SELECT b.id, b.title, b.author, b.isbn, b.year, b.status 
              FROM books b 
              JOIN issues i ON b.id = i.book_id 
              WHERE i.user_id = ? AND i.return_date IS NULL`
    rows, err := r.db.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    books := []Book{}
    for rows.Next() {
        var b Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
            return nil, err
        }
        books = append(books, b)
    }
    return books, nil
}

type BookService struct {
    bookRepo *BookRepo
}

func NewBookService(bookRepo *BookRepo) *BookService {
    return &BookService{bookRepo: bookRepo}
}

func (s *BookService) CreateBook(req CreateBookRequest) (*Book, error) {
    if req.Title == "" || req.Author == "" || req.ISBN == "" || req.Year == 0 {
        return nil, errors.New("title, author, isbn, year are required")
    }
    book := &Book{
        ID:     uuid.New().String(),
        Title:  req.Title,
        Author: req.Author,
        ISBN:   req.ISBN,
        Year:   req.Year,
        Status: "Available",
    }
    if err := s.bookRepo.Create(book); err != nil {
        return nil, err
    }
    return book, nil
}

func (s *BookService) GetBooks(limit, offset int, author, status string) ([]Book, error) {
    if limit <= 0 {
        limit = 10
    }
    if offset < 0 {
        offset = 0
    }
    return s.bookRepo.GetAll(limit, offset, author, status)
}

func (s *BookService) GetBookByID(id string) (*Book, error) {
    book, err := s.bookRepo.GetByID(id)
    if err != nil {
        return nil, err
    }
    if book == nil {
        return nil, errors.New("book not found")
    }
    return book, nil
}

func (s *BookService) UpdateBook(id string, req UpdateBookRequest) (*Book, error) {
    existing, err := s.bookRepo.GetByID(id)
    if err != nil {
        return nil, err
    }
    if existing == nil {
        return nil, errors.New("book not found")
    }
    if req.Title != "" {
        existing.Title = req.Title
    }
    if req.Author != "" {
        existing.Author = req.Author
    }
    if req.ISBN != "" {
        existing.ISBN = req.ISBN
    }
    if req.Year != 0 {
        existing.Year = req.Year
    }
    if err := s.bookRepo.Update(id, existing); err != nil {
        return nil, err
    }
    return existing, nil
}

type UserService struct {
    userRepo  *UserRepo
    issueRepo *IssueRepo
}

func NewUserService(userRepo *UserRepo, issueRepo *IssueRepo) *UserService {
    return &UserService{
        userRepo:  userRepo,
        issueRepo: issueRepo,
    }
}

func (s *UserService) RegisterUser(req CreateUserRequest) (*User, error) {
    if req.Name == "" || req.Email == "" {
        return nil, errors.New("name and email are required")
    }
    user := &User{
        ID:              uuid.New().String(),
        Name:            req.Name,
        Email:           req.Email,
        RegistrationDate: time.Now(),
    }
    if err := s.userRepo.Create(user); err != nil {
        return nil, err
    }
    return user, nil
}

func (s *UserService) GetUserBooks(userID string) ([]Book, error) {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, errors.New("user not found")
    }
    return s.issueRepo.GetBooksByUser(userID)
}

type IssueService struct {
    db        *sql.DB
    bookRepo  *BookRepo
    userRepo  *UserRepo
    issueRepo *IssueRepo
}

func NewIssueService(db *sql.DB, bookRepo *BookRepo, userRepo *UserRepo, issueRepo *IssueRepo) *IssueService {
    return &IssueService{
        db:        db,
        bookRepo:  bookRepo,
        userRepo:  userRepo,
        issueRepo: issueRepo,
    }
}

func (s *IssueService) IssueBook(req IssueBookRequest) error {
    book, err := s.bookRepo.GetByID(req.BookID)
    if err != nil {
        return err
    }
    if book == nil {
        return errors.New("book not found")
    }
    if book.Status != "Available" {
        return errors.New("book is already issued")
    }

    user, err := s.userRepo.GetByID(req.UserID)
    if err != nil {
        return err
    }
    if user == nil {
        return errors.New("user not found")
    }

    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.Exec("UPDATE books SET status = 'Issued' WHERE id = ?", req.BookID)
    if err != nil {
        return err
    }

    _, err = tx.Exec("INSERT INTO issues (book_id, user_id, issue_date, due_date) VALUES (?, ?, ?, ?)",
        req.BookID, req.UserID, time.Now(), time.Now().AddDate(0, 0, 14))
    if err != nil {
        return err
    }

    return tx.Commit()
}

func (s *IssueService) ReturnBook(req ReturnBookRequest) error {
    active, err := s.issueRepo.GetActiveIssue(req.BookID, req.UserID)
    if err != nil {
        return err
    }
    if active == nil {
        return errors.New("no active issue found for this book and user")
    }

    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.Exec("UPDATE issues SET return_date = ? WHERE id = ?", time.Now(), active.ID)
    if err != nil {
        return err
    }

    _, err = tx.Exec("UPDATE books SET status = 'Available' WHERE id = ?", req.BookID)
    if err != nil {
        return err
    }

    return tx.Commit()
}

type responseWriter struct {
    http.ResponseWriter
    status int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}
            next.ServeHTTP(wrapped, r)
            logger.Info("request",
                "method", r.Method,
                "path", r.URL.Path,
                "status", wrapped.status,
                "duration_ms", time.Since(start).Milliseconds(),
                "remote_addr", r.RemoteAddr,
            )
        })
    }
}

type BookHandler struct {
    service *BookService
    logger  *slog.Logger
}

func NewBookHandler(service *BookService, logger *slog.Logger) *BookHandler {
    return &BookHandler{service: service, logger: logger}
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
    var req CreateBookRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    book, err := h.service.CreateBook(req)
    if err != nil {
        h.logger.Error("create book failed", "error", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(book)
}

func (h *BookHandler) GetAllBooks(w http.ResponseWriter, r *http.Request) {
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
    author := r.URL.Query().Get("author")
    status := r.URL.Query().Get("status")

    books, err := h.service.GetBooks(limit, offset, author, status)
    if err != nil {
        h.logger.Error("get books failed", "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    book, err := h.service.GetBookByID(id)
    if err != nil {
        if err.Error() == "book not found" {
            http.Error(w, "book not found", http.StatusNotFound)
            return
        }
        h.logger.Error("get book by id failed", "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(book)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    var req UpdateBookRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    book, err := h.service.UpdateBook(id, req)
    if err != nil {
        if err.Error() == "book not found" {
            http.Error(w, "book not found", http.StatusNotFound)
            return
        }
        h.logger.Error("update book failed", "error", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(book)
}

type UserHandler struct {
    service *UserService
    logger  *slog.Logger
}

func NewUserHandler(service *UserService, logger *slog.Logger) *UserHandler {
    return &UserHandler{service: service, logger: logger}
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    user, err := h.service.RegisterUser(req)
    if err != nil {
        h.logger.Error("register user failed", "error", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetUserBooks(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    books, err := h.service.GetUserBooks(id)
    if err != nil {
        if err.Error() == "user not found" {
            http.Error(w, "user not found", http.StatusNotFound)
            return
        }
        h.logger.Error("get user books failed", "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}

type IssueHandler struct {
    service *IssueService
    logger  *slog.Logger
}

func NewIssueHandler(service *IssueService, logger *slog.Logger) *IssueHandler {
    return &IssueHandler{service: service, logger: logger}
}

func (h *IssueHandler) IssueBook(w http.ResponseWriter, r *http.Request) {
    var req IssueBookRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    err := h.service.IssueBook(req)
    if err != nil {
        h.logger.Error("issue book failed", "error", err)
        status := http.StatusBadRequest
        if err.Error() == "book not found" || err.Error() == "user not found" {
            status = http.StatusNotFound
        }
        http.Error(w, err.Error(), status)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func (h *IssueHandler) ReturnBook(w http.ResponseWriter, r *http.Request) {
    var req ReturnBookRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    err := h.service.ReturnBook(req)
    if err != nil {
        h.logger.Error("return book failed", "error", err)
        status := http.StatusBadRequest
        if err.Error() == "no active issue found for this book and user" {
            status = http.StatusNotFound
        }
        http.Error(w, err.Error(), status)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func runMigrations(db *sql.DB) error {
    migrations := []string{
        `CREATE TABLE IF NOT EXISTS books (
            id TEXT PRIMARY KEY,
            title TEXT NOT NULL,
            author TEXT NOT NULL,
            isbn TEXT NOT NULL UNIQUE,
            year INTEGER NOT NULL,
            status TEXT CHECK(status IN ('Available', 'Issued')) NOT NULL DEFAULT 'Available'
        );`,
        `CREATE TABLE IF NOT EXISTS users (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            registration_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );`,
        `CREATE TABLE IF NOT EXISTS issues (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            book_id TEXT NOT NULL,
            user_id TEXT NOT NULL,
            issue_date DATETIME NOT NULL,
            due_date DATETIME NOT NULL,
            return_date DATETIME,
            FOREIGN KEY(book_id) REFERENCES books(id),
            FOREIGN KEY(user_id) REFERENCES users(id)
        );`,
        `CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);`,
        `CREATE INDEX IF NOT EXISTS idx_books_status ON books(status);`,
        `CREATE INDEX IF NOT EXISTS idx_issues_user_id ON issues(user_id);`,
        `CREATE INDEX IF NOT EXISTS idx_issues_book_id ON issues(book_id);`,
    }
    for _, stmt := range migrations {
        if _, err := db.Exec(stmt); err != nil {
            return err
        }
    }
    return nil
}

func main() {
    cfg := LoadConfig()

    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    db, err := sql.Open("sqlite", cfg.DBPath)
    if err != nil {
        logger.Error("failed to open database", "error", err)
        os.Exit(1)
    }
    defer db.Close()

    if err := runMigrations(db); err != nil {
        logger.Error("migration failed", "error", err)
        os.Exit(1)
    }

    bookRepo := NewBookRepo(db)
    userRepo := NewUserRepo(db)
    issueRepo := NewIssueRepo(db)

    bookService := NewBookService(bookRepo)
    userService := NewUserService(userRepo, issueRepo)
    issueService := NewIssueService(db, bookRepo, userRepo, issueRepo)

    bookHandler := NewBookHandler(bookService, logger)
    userHandler := NewUserHandler(userService, logger)
    issueHandler := NewIssueHandler(issueService, logger)

    r := chi.NewRouter()
    r.Use(middleware.Recoverer)
    r.Use(LoggingMiddleware(logger))

    r.Route("/books", func(r chi.Router) {
        r.Post("/", bookHandler.CreateBook)
        r.Get("/", bookHandler.GetAllBooks)
        r.Get("/{id}", bookHandler.GetBookByID)
        r.Put("/{id}", bookHandler.UpdateBook)
    })

    r.Route("/users", func(r chi.Router) {
        r.Post("/", userHandler.RegisterUser)
        r.Get("/{id}/books", userHandler.GetUserBooks)
    })

    r.Post("/issues", issueHandler.IssueBook)
    r.Post("/returns", issueHandler.ReturnBook)

    addr := ":" + cfg.Port
    logger.Info("starting server", "address", addr)
    if err := http.ListenAndServe(addr, r); err != nil {
        logger.Error("server failed", "error", err)
        os.Exit(1)
    }
}