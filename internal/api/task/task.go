package task

import "pwsp/internal/api/reference"

type Task struct {
	ID          int                  `json:"taskId"`
	Name        string               `json:"taskName,omitempty"`
	TaskTitle   string               `json:"taskTitle"`
	Description string               `json:"description,omitempty"`
	Status      *reference.Reference `json:"taskStatus,omitempty"`

	/*
		taskTitle
		workspace
		project
		owner
		assignee
		taskStatus
		taskPriority
		taskType
		startDate
		dueDate
		estimate
		createdDate
		lastModifiedDate
		documentId
		childTasks*/
}

type PageableTask struct {
	Tasks []Task `json:"tasks"`
	Count int    `json:"totalCount"`
}
