// Business logic (core processing)
//

package task

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Service struct: business logic layer
type Service struct {
	storage *Storage // Depends on Storage for data persistence
	tasks   []Task   // In-memory task list
	nextID  int      // Next ID for newly created tasks
}

// Constructor: create a Service instance
func NewService(storage *Storage) (*Service, error) {
	// Load existing data from file
	tasks, err := storage.Load()
	if err != nil {
		return nil, err
	}

	// Find the maximum ID; +1 becomes the next new ID
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	return &Service{
		storage: storage,
		tasks:   tasks,
		nextID:  maxID + 1,
	}, nil
}

// Add method: add a new task
func (s *Service) Add(title string, priority Priority, tags []string) *Task {
	// 1. Create Task struct (take address & return *Task)
	task := &Task{
		ID:        s.nextID,   // assigned ID
		Title:     title,      // title
		Done:      false,      // default not done
		Priority:  priority,   // priority
		Tags:      tags,       // tags
		CreatedAt: time.Now(), // current time
	}
	s.tasks = append(s.tasks, *task) // Add to memory list
	s.nextID++                       // ID increment
	s.save()                         // Save to file
	return task
}

// List method: get task list (supports filtering and sorting)
func (s *Service) List(filterTag string, showAll bool) []Task {
	var result []Task

	// 筛选
	for _, t := range s.tasks {
		// Skip completed tasks (unless showAll=true)
		if !showAll && t.Done {
			continue
		}
		// Filter by tag if specified
		if filterTag != "" && !contains(t.Tags, filterTag) {
			continue
		}
		result = append(result, t)
	}

	//: sort by completion status, priority, then ID
	sort.Slice(result, func(i, j int) bool {
		// Sort completed tasks first
		if result[i].Done != result[j].Done {
			return !result[i].Done
		}
		// Sort by priority
		if result[i].Priority != result[j].Priority {
			return priorityWeight(result[i].Priority) > priorityWeight(result[j].Priority)
		}
		// Sort by task ID finally
		return result[i].ID < result[j].ID
	})

	return result
}

// Done method: mark task as completed
func (s *Service) Done(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			if s.tasks[i].Done {
				return fmt.Errorf("Task #%d is already completed", id)
			}
			s.tasks[i].Complete() // Call model.go Complete method
			return s.save()
		}
	}
	return fmt.Errorf("Task #%d does not exist", id)
}

// Delete method: delete a task
func (s *Service) Delete(id int) error {
	for i, t := range s.tasks {
		if t.ID == id {
			// Slice deletion: concatenate the parts before and after the element at index i
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return s.save()
		}
	}
	return fmt.Errorf("Task #%d does not exist", id)
}

// Stats method: get statistics
func (s *Service) Stats() (total, completed, pending int) {
	total = len(s.tasks)
	for _, t := range s.tasks {
		if t.Done {
			completed++
		}
	}
	pending = total - completed
	return // Return the three variables directly
}

// save method: save task list to file
func (s *Service) save() error {
	return s.storage.Save(s.tasks)
}

// contains function: check if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) { // EqualFold ignores case
			return true
		}
	}
	return false
}

// priorityWeight function: convert priority to a weight number
func priorityWeight(p Priority) int {
	switch p {
	case PriorityHigh:
		return 3
	case PriorityMedium:
		return 2
	case PriorityLow:
		return 1
	default:
		return 0
	}
}
