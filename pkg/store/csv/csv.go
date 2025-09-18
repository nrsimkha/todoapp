package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"todoapp/pkg/types"
)

type TaskStore struct {
	Tasks    []types.Task
	NextID   int
	FileName string
}

func New(csvFilePath string) (*TaskStore, error) {
	var s TaskStore
	data, err := os.Open(csvFilePath)

	if err != nil {
		return emptyStore(csvFilePath) // if file doesn't exist, create a new store
	}
	defer data.Close()
	r := csv.NewReader(data)
	for {
		record, err := r.Read()

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv data: %v", err)
		}
		if strings.TrimSpace(record[0]) == "ID" {
			continue // skip header row
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("convert id(string) to int: %v", err)
		}
		completed, err := strconv.ParseBool(strings.TrimSpace(record[3]))
		if err != nil {
			return nil, fmt.Errorf("convert completed(string) to bool: %v", err)
		}
		t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(record[2]))
		if err != nil {
			return nil, fmt.Errorf("convert CreatedAt(string) to time.Time: %v", err)
		}
		newTask := types.Task{
			ID:          id,
			Description: record[1],
			CreatedAt:   t,
			Completed:   completed,
		}
		s.Tasks = append(s.Tasks, newTask)
		s.NextID++
	}
	s.FileName = csvFilePath
	s.NextID++
	return &s, nil
}

func (s *TaskStore) AddTask(description string) error {
	newTask := types.Task{
		ID:          s.NextID,
		Description: description,
		CreatedAt:   time.Now(),
		Completed:   false,
	}
	s.Tasks = append(s.Tasks, newTask)
	s.NextID++
	if err := s.updateStore(); err != nil {
		return fmt.Errorf("failed to update store: %v", err)
	}
	return nil

}

func (s *TaskStore) MarkComplete(taskId int) error {
	for i, task := range s.Tasks {
		if task.ID == taskId {
			task.Completed = true
			s.Tasks[i] = task
			if err := s.updateStore(); err != nil {
				return fmt.Errorf("failed to update store: %v", err)
			}
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", taskId)
}

func (s *TaskStore) DeleteTask(taskId int) error {
	for i, task := range s.Tasks {
		if task.ID == taskId {
			s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
			if err := s.updateStore(); err != nil {
				return fmt.Errorf("failed to update store: %v", err)
			}
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", taskId)
}

func (s *TaskStore) ListTasks() ([]types.Task, error) {
	return s.Tasks, nil
}

func (s *TaskStore) Clear() error {
	s.Tasks = []types.Task{}
	s.NextID = 1
	if err := s.updateStore(); err != nil {
		return fmt.Errorf("failed to update store: %v", err)
	}
	return nil
}

func emptyStore(csvFilePath string) (*TaskStore, error) {
	_, err := os.Create("tasks.csv")
	if err != nil {
		return nil, fmt.Errorf("creating file: %v", err)
	}
	return &TaskStore{
		Tasks:    []types.Task{},
		NextID:   1,
		FileName: csvFilePath,
	}, nil
}

func (s *TaskStore) updateStore() error {
	if err := os.Truncate(s.FileName, 0); err != nil {
		return fmt.Errorf("truncate file: %v", err)
	}
	f, err := os.OpenFile(s.FileName, os.O_WRONLY, 0666)
	if err != nil {
		return fmt.Errorf("open file: %v", err)
	}
	defer f.Close()
	err = csv.NewWriter(f).WriteAll(convertToCSV(s.Tasks)) // calls Flush internally
	if err != nil {
		return fmt.Errorf("writing to CSV file: %v", err)
	}
	return nil
}

func convertToCSV(tasks []types.Task) [][]string {
	csvData := [][]string{
		{"ID", "Description", "CreatedAt", "Completed"}}
	for _, task := range tasks {
		record := []string{
			strconv.Itoa(task.ID),
			task.Description,
			task.CreatedAt.Format(time.RFC3339),
			strconv.FormatBool(task.Completed),
		}
		csvData = append(csvData, record)
	}
	return csvData
}
