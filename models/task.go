package models

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TaskInput struct {
	Title string `json:"title" binding:"required"`
	Done bool `json:"done"`
}