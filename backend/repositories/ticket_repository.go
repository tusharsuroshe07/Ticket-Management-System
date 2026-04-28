package repositories

import (
	"backend/models"
	"gorm.io/gorm"
)

type TicketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

// CreateTicket inserts a new ticket into the database
func (r *TicketRepository) CreateTicket(ticket *models.Ticket) error {
	return r.db.Create(ticket).Error
}

// FindAllTickets retrieves all tickets, optionally filtering by search query
func (r *TicketRepository) FindAllTickets(query string) ([]models.Ticket, error) {
	var tickets []models.Ticket
	dbQuery := r.db.Order("created_at desc")
	if query != "" {
		dbQuery = dbQuery.Where("title LIKE ? OR description LIKE ?", "%"+query+"%", "%"+query+"%")
	}
	err := dbQuery.Find(&tickets).Error
	return tickets, err
}

// FindTicketByID retrieves a ticket along with its responses
func (r *TicketRepository) FindTicketByID(id uint) (*models.Ticket, error) {
	var ticket models.Ticket
	err := r.db.Preload("Responses").First(&ticket, id).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// UpdateTicketStatus updates the status of an existing ticket
func (r *TicketRepository) UpdateTicketStatus(id uint, status string) error {
	return r.db.Model(&models.Ticket{}).Where("id = ?", id).Update("status", status).Error
}

// AddResponse adds a response to an existing ticket
func (r *TicketRepository) AddResponse(response *models.Response) error {
	return r.db.Create(response).Error
}
