package main

import (
	"errors"
	"fmt"

	notificationservice "github.com/Kal-el21/backend/internal/domain/notification/service"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
	taskrepo "github.com/Kal-el21/backend/internal/domain/task/repository"
)

// sendTaskReminders mengingatkan assignee tentang task yang terlambat atau segera jatuh tempo,
// paling banyak sekali sehari per task. Kegagalan satu task tidak menghentikan yang lain.
func sendTaskReminders(tasks taskrepo.TaskRepository, assignees taskrepo.AssigneeRepository, notifSvc notificationservice.NotificationService) error {
	remind := func(list []taskentity.Task, err error, notifType, title string, message func(taskentity.Task) string) error {
		for _, task := range list {
			active, findErr := assignees.FindActiveByTaskID(task.ID)
			err = errors.Join(err, findErr)
			for _, assignee := range active {
				err = errors.Join(err, notifSvc.CreateOncePerDay(notificationservice.CreateNotificationParams{
					UserID:     assignee.UserID,
					Type:       notifType,
					Title:      title,
					Message:    message(task),
					EntityType: "TASK",
					EntityID:   &task.ID,
					ActionURL:  fmt.Sprintf("/projects/%d/tasks/%d", task.ProjectID, task.ID),
				}))
			}
		}
		return err
	}

	overdue, overdueErr := tasks.FindOverdue()
	dueSoon, dueSoonErr := tasks.FindDueSoon()
	return errors.Join(
		remind(overdue, overdueErr, "TASK_OVERDUE", "Task Overdue", func(t taskentity.Task) string {
			return fmt.Sprintf("Task \"%s\" is overdue.", t.Title)
		}),
		remind(dueSoon, dueSoonErr, "TASK_DUE_SOON", "Task Due Soon", func(t taskentity.Task) string {
			return fmt.Sprintf("Task \"%s\" is due on %s.", t.Title, t.DueDate.Format("2006-01-02"))
		}),
	)
}
