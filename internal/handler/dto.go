package handler

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateCategoryRequest struct {
	Name string `json:"name"`
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	UserID      int64  `json:"user_id"`
	CategoryID  int64  `json:"category_id"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status"`
}
