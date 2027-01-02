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
	remind := func(list []taskentity.Task, err error, notifType string, args func(taskentity.Task) []any) error {
		for _, task := range list {
			active, findErr := assignees.FindActiveByTaskID(task.ID)
			err = errors.Join(err, findErr)
			for _, assignee := range active {
				err = errors.Join(err, notifSvc.CreateOncePerDay(notificationservice.CreateNotificationParams{
					UserID:     assignee.UserID,
					Type:       notifType,
					Args:       args(task),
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
		remind(overdue, overdueErr, "TASK_OVERDUE", func(t taskentity.Task) []any {
			return []any{t.Title}
		}),
		remind(dueSoon, dueSoonErr, "TASK_DUE_SOON", func(t taskentity.Task) []any {
			return []any{t.Title, t.DueDate.Format("2006-01-02")}
		}),
	)
}
