package handlers

import (
	"strconv"
	"strings"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.Status(200).JSON(fiber.Map{
		"status": "success",
		"data":   tasks,
	})
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid task id format",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "task not found",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"status": "success",
		"data":   task,
	})
}

func CreateTask(c *fiber.Ctx) error {
	var input models.TaskInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid request body",
		})
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "title is required",
		})
	}
	
	task := models.Task{
		Title: input.Title,
		Done:  input.Done,
	}

	createdTask := store.AddTask(task)

	return c.Status(201).JSON(fiber.Map{
		"status": "success",
		"data":   createdTask,
	})
}

func UpdateTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid task id format",
		})
	}

	var input models.TaskInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid request body",
		})
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "title is required",
		})
	}

	task := models.Task{
		Title: input.Title,
		Done:  input.Done,
	}

	updated := store.UpdateTask(id, task)
	if updated == nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "task not found",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"status": "success",
		"data":   updated,
	})
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid task id format",
		})
	}

	deleted := store.DeleteTask(id)
	if !deleted {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "task not found",
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"status":  "success",
		"message": "task successfully deleted",
	})
}
