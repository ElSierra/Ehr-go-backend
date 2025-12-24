package handlers

import (
	"backend/internal/middleware"
	"backend/internal/store"
	"backend/internal/util"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type PatientRequest struct {
	ID          string `json:"id"`
	FullName    string `json:"fullName" validate:"required,min=2,max=100"`
	DateOfBirth string `json:"dob" validate:"required,datetime=2006-01-02"`
	Gender      string `json:"gender" validate:"required,oneof=male female other"`
	Phone       string `json:"phone" validate:"required"`
}

type EncounterRequest struct {
	PatientID string `json:"patientId" validate:"required,uuid"`
	Notes     string `json:"notes" validate:"required,min=5"`
}

type EncounterPrescriptionResponse struct {
	EncounterID        string                   `json:"encounterId"`
	PatientID          string                   `json:"patientId"`
	ClinicianID        *string                  `json:"clinicianId,omitempty"`
	ClinicianRole      *string                  `json:"clinicianRole,omitempty"`
	Notes              *string                  `json:"notes,omitempty"`
	EncounterCreatedAt *string                  `json:"encounterCreatedAt,omitempty"`
	EncounterUpdatedAt *string                  `json:"encounterUpdatedAt,omitempty"`
	Prescription       *PrescriptionInEncounter `json:"prescription,omitempty"`
}

type PrescriptionInEncounter struct {
	PrescriptionID string  `json:"prescriptionId"`
	DrugName       string  `json:"drugName"`
	Dosage         string  `json:"dosage"`
	Frequency      string  `json:"frequency"`
	Duration       string  `json:"duration"`
	CreatedBy      string  `json:"createdBy"`
	CreatedByEmail *string `json:"createdByEmail,omitempty"`
	CreatedByRole  *string `json:"createdByRole,omitempty"`
	CreatedAt      *string `json:"createdAt,omitempty"`
	UpdatedAt      *string `json:"updatedAt,omitempty"`
}

func (h *Handler) CreatePatient(w http.ResponseWriter, r *http.Request) {
	var patientRequest PatientRequest

	layout := "2006-01-02"
	user := middleware.GetUser(r)

	json.NewDecoder(r.Body).Decode(&patientRequest)

	err := h.Validate.Struct(patientRequest)

	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := time.Parse(layout, patientRequest.DateOfBirth)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
	}
	patient := store.CreatePatientParams{
		FullName:    patientRequest.FullName,
		DateOfBirth: t,
		Gender:      store.GenderType(patientRequest.Gender),
		Phone: sql.NullString{
			String: patientRequest.Phone,
			Valid:  true,
		},
	}

	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)

	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	qtx := h.Service.Repo.WithTx(tx)

	patientCreate, err := qtx.CreatePatient(r.Context(), patient)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "CREATE",
		EntityType: "patients",
		EntityID:   patientCreate.ID,
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	patientResponse := PatientRequest{
		ID:          patientCreate.ID.String(),
		FullName:    patient.FullName,
		DateOfBirth: patient.DateOfBirth.GoString(),
		Gender:      string(patient.Gender),
		Phone:       patientCreate.Phone.String,
	}
	util.SendSuccessResponse(w, "patient created", util.Response{
		"patient": patientResponse,
	}, http.StatusCreated)
}

func (h Handler) GetSinglePatient(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	uuidId, err := uuid.Parse(id)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	user := middleware.GetUser(r)

	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	qtx := h.Service.Repo.WithTx(tx)

	patient, err := qtx.GetPatient(r.Context(), uuidId)
	if err != nil {
		if err == sql.ErrNoRows {
			util.SendErrorMessage(w, http.StatusNotFound, "patient not found")
			return
		}
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "READ",
		EntityType: "patients",
		EntityID:   patient.ID,
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	patientResponse := PatientRequest{
		ID:          patient.ID.String(),
		FullName:    patient.FullName,
		DateOfBirth: patient.DateOfBirth.Format("2006-01-02"),
		Gender:      string(patient.Gender),
		Phone:       patient.Phone.String,
	}

	util.SendSuccessResponse(w, "patient retrieved successfully", util.Response{
		"patient": patientResponse,
	}, http.StatusOK)
}

func (h Handler) GetAllPatients(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)

	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	qtx := h.Service.Repo.WithTx(tx)

	patients, err := qtx.GetAllPatients(r.Context())
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Create audit log for listing patients
	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "LIST",
		EntityType: "patients",
		EntityID:   uuid.Nil, // Use Nil UUID for list operations
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	patientResponses := make([]PatientRequest, 0, len(patients))
	for _, patient := range patients {
		patientResponses = append(patientResponses, PatientRequest{
			ID:          patient.ID.String(),
			FullName:    patient.FullName,
			DateOfBirth: patient.DateOfBirth.Format("2006-01-02"),
			Gender:      string(patient.Gender),
			Phone:       patient.Phone.String,
		})
	}

	util.SendSuccessResponse(w, "patients retrieved successfully", util.Response{
		"patients": patientResponses,
		"count":    len(patientResponses),
	}, http.StatusOK)
}

func (h *Handler) CreateEncounter(w http.ResponseWriter, r *http.Request) {
	var encounterRequest EncounterRequest
	user := middleware.GetUser(r)

	err := json.NewDecoder(r.Body).Decode(&encounterRequest)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Validate.Struct(encounterRequest)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	patientUUID, err := uuid.Parse(encounterRequest.PatientID)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, "invalid patient ID")
		return
	}

	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	qtx := h.Service.Repo.WithTx(tx)

	encounterParams := store.CreateEncountersParams{
		PatientID: patientUUID,
		Notes: sql.NullString{
			String: encounterRequest.Notes,
			Valid:  true,
		},
		ClinicianID: uuid.NullUUID{
			UUID:  user.User.ID,
			Valid: true,
		},
		ClinicianRole: store.NullUserRole{
			UserRole: store.UserRole(user.Role),
			Valid:    true,
		},
	}

	encounter, err := qtx.CreateEncounters(r.Context(), encounterParams)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "CREATE",
		EntityType: "encounters",
		EntityID:   encounter.ID,
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendSuccessResponse(w, "encounter created", util.Response{
		"encounter": encounter,
	}, http.StatusCreated)
}

func (h *Handler) CreatePrescription(w http.ResponseWriter, r *http.Request) {
	var prescriptionRequest struct {
		EncounterID string `json:"encounterId" validate:"required,uuid"`
		DrugName    string `json:"drugName" validate:"required,min=2,max=100"`
		Dosage      string `json:"dosage" validate:"required,min=1,max=50"`
		Frequency   string `json:"frequency" validate:"required,min=1,max=50"`
		Duration    string `json:"duration" validate:"required,min=1,max=50"`
	}
	user := middleware.GetUser(r)
	err := json.NewDecoder(r.Body).Decode(&prescriptionRequest)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Validate.Struct(prescriptionRequest)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	encounterUUID, err := uuid.Parse(prescriptionRequest.EncounterID)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, "invalid encounter ID")
		return
	}
	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()
	qtx := h.Service.Repo.WithTx(tx)
	prescriptionParams := store.CreatePrescriptionParams{
		EncounterID: encounterUUID,
		DrugName:    prescriptionRequest.DrugName,
		Dosage:      prescriptionRequest.Dosage,
		Frequency:   prescriptionRequest.Frequency,
		Duration:    prescriptionRequest.Duration,
		CreatedBy:   user.User.ID,
	}
	prescription, err := qtx.CreatePrescription(r.Context(), prescriptionParams)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "CREATE",
		EntityType: "prescriptions",
		EntityID:   prescription.ID,
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	util.SendSuccessResponse(w, "prescription created", util.Response{
		"prescription": prescription,
	}, http.StatusCreated)
}

func (h *Handler) GetEncounterPrescriptions(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")
	h.Logger.Printf("Your id is %v", id)
	patientId, err := uuid.Parse(id)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, "invalid encounter ID")
		return
	}
	user := middleware.GetUser(r)
	tx, err := h.Service.ConnPool.BeginTx(r.Context(), nil)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()
	qtx := h.Service.Repo.WithTx(tx)
	prescriptions, err := qtx.GetEncountersWithPrescriptionsByPatient(r.Context(), patientId)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	err = qtx.CreateAuditLog(r.Context(), store.CreateAuditLogParams{
		UserRole:   store.UserRole(user.Role),
		Action:     "READ",
		EntityType: "prescriptions",
		EntityID:   patientId,
		CreatedBy:  user.User.ID,
	})
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Format response in camelCase without Valid fields
	responses := make([]EncounterPrescriptionResponse, 0, len(prescriptions))
	for _, p := range prescriptions {
		resp := EncounterPrescriptionResponse{
			EncounterID: p.EncounterID.String(),
			PatientID:   p.PatientID.String(),
		}

		// Handle optional ClinicianID
		if p.ClinicianID.Valid {
			clinicianID := p.ClinicianID.UUID.String()
			resp.ClinicianID = &clinicianID
		}

		// Handle optional ClinicianRole
		if p.ClinicianRole.Valid {
			role := string(p.ClinicianRole.UserRole)
			resp.ClinicianRole = &role
		}

		// Handle optional Notes
		if p.Notes.Valid {
			resp.Notes = &p.Notes.String
		}

		// Handle optional EncounterCreatedAt
		if p.EncounterCreatedAt.Valid {
			createdAt := p.EncounterCreatedAt.Time.Format(time.RFC3339)
			resp.EncounterCreatedAt = &createdAt
		}

		// Handle optional EncounterUpdatedAt
		if p.EncounterUpdatedAt.Valid {
			updatedAt := p.EncounterUpdatedAt.Time.Format(time.RFC3339)
			resp.EncounterUpdatedAt = &updatedAt
		}

		// Handle Prescription if it exists
		if p.PrescriptionID.Valid && p.DrugName.Valid {
			prescription := &PrescriptionInEncounter{
				PrescriptionID: p.PrescriptionID.UUID.String(),
				DrugName:       p.DrugName.String,
				Dosage:         p.Dosage.String,
				Frequency:      p.Frequency.String,
				Duration:       p.Duration.String,
			}

			if p.CreatedBy.Valid {
				prescription.CreatedBy = p.CreatedBy.UUID.String()
			}

			if p.CreatedByEmail.Valid {
				prescription.CreatedByEmail = &p.CreatedByEmail.String
			}

			if p.CreatedByRole.Valid {
				role := string(p.CreatedByRole.UserRole)
				prescription.CreatedByRole = &role
			}

			if p.PrescriptionCreatedAt.Valid {
				createdAt := p.PrescriptionCreatedAt.Time.Format(time.RFC3339)
				prescription.CreatedAt = &createdAt
			}

			if p.PrescriptionUpdatedAt.Valid {
				updatedAt := p.PrescriptionUpdatedAt.Time.Format(time.RFC3339)
				prescription.UpdatedAt = &updatedAt
			}

			resp.Prescription = prescription
		}

		responses = append(responses, resp)
	}

	util.SendSuccessResponse(w, "prescriptions retrieved successfully", util.Response{
		"encounters": responses,
		"count":      len(responses),
	}, http.StatusOK)
}
