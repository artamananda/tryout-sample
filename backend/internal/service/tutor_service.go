package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TutorService manages tutor accounts and what they may see: the discussion
// (answer keys, explanations and how participants answered) of every tryout
// in the programs they teach, at any time.
type TutorService struct {
	DB          *gorm.DB
	UserService *UserService
}

// ---------- admin: managing tutors ----------

func (service *TutorService) parsePrograms(ctx context.Context, raw []string) ([]uuid.UUID, error) {
	seen := map[uuid.UUID]bool{}
	ids := []uuid.UUID{}
	for _, value := range raw {
		id, err := uuid.Parse(strings.TrimSpace(value))
		if err != nil {
			return nil, exception.BadRequestError{Message: "program tidak valid"}
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		var count int64
		if err := service.DB.WithContext(ctx).Model(&entity.Program{}).Where("program_id IN ?", ids).Count(&count).Error; err != nil {
			return nil, err
		}
		if int(count) != len(ids) {
			return nil, exception.BadRequestError{Message: "program tidak ditemukan"}
		}
	}
	return ids, nil
}

func (service *TutorService) setPrograms(tx *gorm.DB, userID uuid.UUID, programIDs []uuid.UUID) error {
	if err := tx.Where("user_id = ?", userID).Delete(&entity.ProgramTutor{}).Error; err != nil {
		return err
	}
	if len(programIDs) == 0 {
		return nil
	}
	links := make([]entity.ProgramTutor, 0, len(programIDs))
	for _, id := range programIDs {
		links = append(links, entity.ProgramTutor{ProgramID: id, UserID: userID, CreatedAt: time.Now()})
	}
	return tx.Create(&links).Error
}

func (service *TutorService) findTutor(ctx context.Context, rawID string) (entity.User, error) {
	var user entity.User
	id, err := uuid.Parse(rawID)
	if err != nil {
		return user, exception.NotFoundError{Message: "tutor tidak ditemukan"}
	}
	err = service.DB.WithContext(ctx).Where("user_id = ? AND role = ?", id, middleware.RoleTutor).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, exception.NotFoundError{Message: "tutor tidak ditemukan"}
	}
	return user, err
}

// List returns every tutor with their programs, newest first.
func (service *TutorService) List(ctx context.Context) ([]model.TutorResponse, error) {
	var users []entity.User
	if err := service.DB.WithContext(ctx).Where("role = ?", middleware.RoleTutor).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		UserID    uuid.UUID
		ProgramID uuid.UUID
		Name      string
	}
	if err := service.DB.WithContext(ctx).Table("program_tutors pt").
		Select("pt.user_id, p.program_id, p.name").Joins("JOIN programs p ON p.program_id = pt.program_id").
		Order("p.name").Scan(&rows).Error; err != nil {
		return nil, err
	}
	programs := map[uuid.UUID][]model.TutorProgram{}
	for _, row := range rows {
		programs[row.UserID] = append(programs[row.UserID], model.TutorProgram{ProgramID: row.ProgramID, Name: row.Name})
	}
	out := make([]model.TutorResponse, 0, len(users))
	for _, user := range users {
		list := programs[user.UserID]
		if list == nil {
			list = []model.TutorProgram{}
		}
		badges := UserBadgesOf(user, nil)
		badges.ProfileMissing = nil
		out = append(out, model.TutorResponse{UserID: user.UserID, Username: user.Username, Name: user.Name, Email: user.Email,
			PictureURL: user.PictureURL, Badges: badges, Programs: list, CreatedAt: user.CreatedAt})
	}
	return out, nil
}

func (service *TutorService) one(ctx context.Context, userID uuid.UUID) (model.TutorResponse, error) {
	list, err := service.List(ctx)
	if err != nil {
		return model.TutorResponse{}, err
	}
	for _, tutor := range list {
		if tutor.UserID == userID {
			return tutor, nil
		}
	}
	return model.TutorResponse{}, exception.NotFoundError{Message: "tutor tidak ditemukan"}
}

// Create makes a new tutor account and links its programs.
func (service *TutorService) Create(ctx context.Context, request model.CreateTutorRequest) (model.TutorResponse, error) {
	programIDs, err := service.parsePrograms(ctx, request.ProgramIDs)
	if err != nil {
		return model.TutorResponse{}, err
	}
	if len(strings.TrimSpace(request.Password)) < 8 {
		return model.TutorResponse{}, exception.BadRequestError{Message: "password minimal 8 karakter"}
	}
	created, err := service.UserService.Create(ctx, model.RegisterRequest{
		Username: request.Username, Name: request.Name, Email: request.Email, Password: request.Password, Role: middleware.RoleTutor,
	})
	if err != nil {
		return model.TutorResponse{}, err
	}
	if err := service.setPrograms(service.DB.WithContext(ctx), created.UserID, programIDs); err != nil {
		return model.TutorResponse{}, err
	}
	return service.one(ctx, created.UserID)
}

// Promote turns an existing participant account into a tutor.
func (service *TutorService) Promote(ctx context.Context, request model.PromoteTutorRequest) (model.TutorResponse, error) {
	programIDs, err := service.parsePrograms(ctx, request.ProgramIDs)
	if err != nil {
		return model.TutorResponse{}, err
	}
	id, err := uuid.Parse(strings.TrimSpace(request.UserID))
	if err != nil {
		return model.TutorResponse{}, exception.BadRequestError{Message: "akun tidak valid"}
	}
	var user entity.User
	if err := service.DB.WithContext(ctx).Where("user_id = ?", id).First(&user).Error; err != nil {
		return model.TutorResponse{}, exception.NotFoundError{Message: "akun tidak ditemukan"}
	}
	switch user.Role {
	case middleware.RoleAdmin:
		return model.TutorResponse{}, exception.BadRequestError{Message: "akun admin tidak bisa dijadikan tutor"}
	case middleware.RoleTutor:
		return model.TutorResponse{}, exception.BadRequestError{Message: "akun ini sudah menjadi tutor"}
	}
	err = service.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.User{}).Where("user_id = ?", id).Updates(map[string]interface{}{"role": middleware.RoleTutor, "updated_at": time.Now()}).Error; err != nil {
			return err
		}
		return service.setPrograms(tx, id, programIDs)
	})
	if err != nil {
		return model.TutorResponse{}, err
	}
	return service.one(ctx, id)
}

// SetPrograms replaces the programs a tutor teaches.
func (service *TutorService) SetPrograms(ctx context.Context, userID string, request model.TutorProgramsRequest) (model.TutorResponse, error) {
	user, err := service.findTutor(ctx, userID)
	if err != nil {
		return model.TutorResponse{}, err
	}
	programIDs, err := service.parsePrograms(ctx, request.ProgramIDs)
	if err != nil {
		return model.TutorResponse{}, err
	}
	if err := service.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return service.setPrograms(tx, user.UserID, programIDs) }); err != nil {
		return model.TutorResponse{}, err
	}
	return service.one(ctx, user.UserID)
}

// ResetPassword sets a new password for a tutor (e.g. one generated in the CMS).
func (service *TutorService) ResetPassword(ctx context.Context, userID string, request model.TutorPasswordRequest) error {
	user, err := service.findTutor(ctx, userID)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(request.Password)) < 8 {
		return exception.BadRequestError{Message: "password minimal 8 karakter"}
	}
	hashed, err := hashPassword(request.Password)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Model(&entity.User{}).Where("user_id = ?", user.UserID).
		Updates(map[string]interface{}{"password": hashed, "updated_at": time.Now()}).Error
}

// Revoke turns a tutor back into a regular participant account. The token
// they already hold stops working for tutor pages at once (the role is
// checked against the database on every tutor request).
func (service *TutorService) Revoke(ctx context.Context, userID string) error {
	user, err := service.findTutor(ctx, userID)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", user.UserID).Delete(&entity.ProgramTutor{}).Error; err != nil {
			return err
		}
		return tx.Model(&entity.User{}).Where("user_id = ?", user.UserID).Updates(map[string]interface{}{"role": middleware.RoleUser, "updated_at": time.Now()}).Error
	})
}

// ---------- tutor: their programs and discussions ----------

// requireTutor checks the account is still a tutor (a revoked tutor's token
// is still valid until it expires, so the role is read from the database).
func (service *TutorService) requireTutor(ctx context.Context, rawID string) (uuid.UUID, error) {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return id, exception.UnauthorizedError{Message: "Invalid or expired JWT"}
	}
	var role string
	err = service.DB.WithContext(ctx).Model(&entity.User{}).Select("role").Where("user_id = ?", id).Scan(&role).Error
	if err != nil {
		return id, err
	}
	if role != middleware.RoleTutor {
		return id, exception.UnauthorizedError{Message: "akses tutor sudah dicabut"}
	}
	return id, nil
}

// MyPrograms lists the tutor's programs with their tryouts.
func (service *TutorService) MyPrograms(ctx context.Context, userID string) ([]model.TutorProgramDetail, error) {
	id, err := service.requireTutor(ctx, userID)
	if err != nil {
		return nil, err
	}
	var programs []entity.Program
	if err := service.DB.WithContext(ctx).Where("program_id IN (?)", service.DB.Table("program_tutors").Select("program_id").Where("user_id = ?", id)).
		Order("name").Find(&programs).Error; err != nil {
		return nil, err
	}
	out := make([]model.TutorProgramDetail, 0, len(programs))
	if len(programs) == 0 {
		return out, nil
	}
	programIDs := make([]uuid.UUID, 0, len(programs))
	for _, p := range programs {
		programIDs = append(programIDs, p.ProgramID)
	}
	var tryouts []struct {
		entity.Tryout
		QuestionCount    int
		ParticipantCount int
	}
	err = service.DB.WithContext(ctx).Table("tryouts t").
		Select(`t.*,
			(SELECT COUNT(*) FROM questions q WHERE q.tryout_id = t.tryout_id) AS question_count,
			(SELECT COUNT(DISTINCT ua.user_id) FROM users_answers ua WHERE ua.tryout_id = t.tryout_id) AS participant_count`).
		Where("t.program_id IN ?", programIDs).Order("t.start_time ASC, t.sequence ASC").Scan(&tryouts).Error
	if err != nil {
		return nil, err
	}
	byProgram := map[uuid.UUID][]model.TutorTryout{}
	for _, t := range tryouts {
		if t.ProgramID == nil {
			continue
		}
		byProgram[*t.ProgramID] = append(byProgram[*t.ProgramID], model.TutorTryout{
			TryoutID: t.TryoutID, Title: t.Title, ScoringMode: t.ScoringMode, StartTime: t.StartTime, EndTime: t.EndTime,
			IsPublished: t.IsPublished, Questions: t.QuestionCount, Participants: t.ParticipantCount,
		})
	}
	for _, p := range programs {
		list := byProgram[p.ProgramID]
		if list == nil {
			list = []model.TutorTryout{}
		}
		out = append(out, model.TutorProgramDetail{ProgramID: p.ProgramID, Name: p.Name, Tryouts: list})
	}
	return out, nil
}

// Review returns a tryout's questions with keys and explanations, and how
// participants answered each one. Tutors only see tryouts of their programs;
// admins see every tryout.
func (service *TutorService) Review(ctx context.Context, authUser middleware.AuthUser, tryoutID string) (model.TutorReviewResponse, error) {
	var out model.TutorReviewResponse
	id, err := uuid.Parse(tryoutID)
	if err != nil {
		return out, exception.NotFoundError{Message: "tryout tidak ditemukan"}
	}
	var tryout entity.Tryout
	if err := service.DB.WithContext(ctx).Where("tryout_id = ?", id).First(&tryout).Error; err != nil {
		return out, exception.NotFoundError{Message: "tryout tidak ditemukan"}
	}
	if !authUser.IsAdmin() {
		userID, err := service.requireTutor(ctx, authUser.UserID)
		if err != nil {
			return out, err
		}
		var allowed int64
		if tryout.ProgramID != nil {
			service.DB.WithContext(ctx).Model(&entity.ProgramTutor{}).Where("program_id = ? AND user_id = ?", *tryout.ProgramID, userID).Count(&allowed)
		}
		if allowed == 0 {
			// Same answer as a missing tryout: no hint about other programs.
			return out, exception.NotFoundError{Message: "tryout tidak ditemukan"}
		}
	}
	if tryout.ProgramID != nil {
		service.DB.WithContext(ctx).Model(&entity.Program{}).Select("name").Where("program_id = ?", *tryout.ProgramID).Scan(&out.ProgramName)
	}

	var questions []entity.Question
	if err := service.DB.WithContext(ctx).Where("tryout_id = ?", id).Order("local_id ASC").Find(&questions).Error; err != nil {
		return out, err
	}
	var answers []struct {
		QuestionID uuid.UUID
		UserAnswer string
		Total      int
	}
	if err := service.DB.WithContext(ctx).Model(&entity.UserAnswer{}).Select("question_id, user_answer, COUNT(*) AS total").
		Where("tryout_id = ? AND user_answer <> ''", id).Group("question_id, user_answer").Scan(&answers).Error; err != nil {
		return out, err
	}
	var participants int64
	service.DB.WithContext(ctx).Model(&entity.UserAnswer{}).Where("tryout_id = ?", id).Distinct("user_id").Count(&participants)

	// Answers are stored as the option text; count them by option position
	// (the first option with that text, as the scoring does).
	byQuestion := map[uuid.UUID]map[string]int{}
	for _, a := range answers {
		if byQuestion[a.QuestionID] == nil {
			byQuestion[a.QuestionID] = map[string]int{}
		}
		byQuestion[a.QuestionID][a.UserAnswer] += a.Total
	}
	out.Stats = map[string]model.TutorQuestionStats{}
	for _, q := range questions {
		chosen := make([]int, len(q.Options))
		answered := 0
		for text, n := range byQuestion[q.QuestionID] {
			answered += n
			for i, option := range q.Options {
				if option == text {
					chosen[i] += n
					break
				}
			}
		}
		out.Stats[q.QuestionID.String()] = model.TutorQuestionStats{Answered: answered, Chosen: chosen}
		options := []string(q.Options)
		if options == nil {
			options = []string{}
		}
		scores := []int64(q.OptionScores)
		if scores == nil {
			scores = []int64{}
		}
		out.Questions = append(out.Questions, model.TutorReviewQuestion{
			QuestionID: q.QuestionID, LocalID: q.LocalID, Type: q.Type, Text: q.Text, ImageUrl: q.ImageUrl,
			Options: options, CorrectAnswer: q.CorrectAnswer, OptionScores: scores, Explanation: q.Explanation,
		})
	}
	if out.Questions == nil {
		out.Questions = []model.TutorReviewQuestion{}
	}
	sort.SliceStable(out.Questions, func(a, b int) bool { return out.Questions[a].LocalID < out.Questions[b].LocalID })
	out.TryoutID, out.Title, out.ScoringMode, out.Participants = tryout.TryoutID, tryout.Title, tryout.ScoringMode, int(participants)
	return out, nil
}
