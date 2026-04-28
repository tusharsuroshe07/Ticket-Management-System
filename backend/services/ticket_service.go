package services

import (
	"backend/models"
	"backend/repositories"
	"errors"
)

type TicketService struct {
	repo *repositories.TicketRepository
}

func NewTicketService(repo *repositories.TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

// CreateTicket validates and creates a new ticket
func (s *TicketService) CreateTicket(title string, description string) (*models.Ticket, error) {
	if title == "" || description == "" {
		return nil, errors.New("title and description are required")
	}
	ticket := &models.Ticket{
		Title:       title,
		Description: description,
		Status:      "Open",
	}
	err := s.repo.CreateTicket(ticket)
	return ticket, err
}

// GetAllTickets fetches all tickets based on an optional search query
func (s *TicketService) GetAllTickets(query string) ([]models.Ticket, error) {
	return s.repo.FindAllTickets(query)
}

// GetTicketByID retrieves a specific ticket
func (s *TicketService) GetTicketByID(id uint) (*models.Ticket, error) {
	return s.repo.FindTicketByID(id)
}

// UpdateTicketStatus ensures valid status transitions
func (s *TicketService) UpdateTicketStatus(id uint, status string) error {
	validStatuses := map[string]bool{
		"Open":        true,
		"In Progress": true,
		"Resolved":    true,
		"Closed":      true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status provided")
	}

	return s.repo.UpdateTicketStatus(id, status)
}

// AddResponse ensures a response is mapped correctly
func (s *TicketService) AddResponse(ticketID uint, content string) (*models.Response, error) {
	if content == "" {
		return nil, errors.New("response content cannot be empty")
	}
	
	// Ensure the ticket exists before adding a response
	_, err := s.repo.FindTicketByID(ticketID)
	if err != nil {
		return nil, errors.New("ticket not found")
	}

	response := &models.Response{
		TicketID: ticketID,
		Content:  content,
	}

	err = s.repo.AddResponse(response)
	return response, err
}
