package models

// AppError merepresentasikan error aplikasi yang membawa HTTP status code.
// Digunakan agar handler bisa membedakan error bisnis (4xx) dari error internal (5xx).
type AppError struct {
	Code    int    // HTTP status code
	Message string // Pesan yang aman ditampilkan ke client
}

func (e *AppError) Error() string {
	return e.Message
}

// ErrBadRequest — validasi input gagal (400)
func ErrBadRequest(message string) *AppError {
	return &AppError{Code: 400, Message: message}
}

// ErrNotFound — resource tidak ditemukan (404)
func ErrNotFound(message string) *AppError {
	return &AppError{Code: 404, Message: message}
}

// ErrUnauthorized — autentikasi gagal (401)
func ErrUnauthorized(message string) *AppError {
	return &AppError{Code: 401, Message: message}
}

// ErrConflict — operasi tidak bisa dilakukan karena state data saat ini (409)
func ErrConflict(message string) *AppError {
	return &AppError{Code: 409, Message: message}
}

// ErrUnprocessable — validasi bisnis lulus format tapi tidak memenuhi aturan (422)
func ErrUnprocessable(message string) *AppError {
	return &AppError{Code: 422, Message: message}
}
