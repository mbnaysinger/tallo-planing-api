package services

import (
	"context"
	"errors"
	"testing"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

// mockActivityRepo é um fake em memória do ActivityRepository
type mockActivityRepo struct {
	byID        map[string]*domain.Activity
	created     []*domain.Activity
	reorders    [][]string
	movedTo     string
	movedWeek   string
	maxPosition int
}

func newMockActivityRepo() *mockActivityRepo {
	return &mockActivityRepo{byID: map[string]*domain.Activity{}, maxPosition: -1}
}

func (m *mockActivityRepo) Create(ctx context.Context, a *domain.Activity) error {
	a.ID = "new-id"
	m.created = append(m.created, a)
	return nil
}
func (m *mockActivityRepo) CreateBatch(ctx context.Context, activities []*domain.Activity) error {
	m.created = append(m.created, activities...)
	return nil
}
func (m *mockActivityRepo) FindByID(ctx context.Context, id string) (*domain.Activity, error) {
	return m.byID[id], nil
}
func (m *mockActivityRepo) FindByPersonAndWeek(ctx context.Context, personID, week string) ([]*domain.Activity, error) {
	return nil, nil
}
func (m *mockActivityRepo) FindByWeek(ctx context.Context, week string, personIDs []string) ([]*domain.Activity, error) {
	return nil, nil
}
func (m *mockActivityRepo) FindByProject(ctx context.Context, projectID string) ([]*domain.Activity, error) {
	return nil, nil
}
func (m *mockActivityRepo) Update(ctx context.Context, a *domain.Activity) error {
	m.byID[a.ID] = a
	return nil
}
func (m *mockActivityRepo) Delete(ctx context.Context, id string) error {
	delete(m.byID, id)
	return nil
}
func (m *mockActivityRepo) MaxPosition(ctx context.Context, personID, date string) (int, error) {
	return m.maxPosition, nil
}
func (m *mockActivityRepo) ReorderDay(ctx context.Context, personID, date string, orderedIDs []string) error {
	m.reorders = append(m.reorders, orderedIDs)
	return nil
}
func (m *mockActivityRepo) MoveAndReorder(ctx context.Context, activityID, personID, targetDate, targetWeek string, orderedIDs []string) error {
	m.movedTo = targetDate
	m.movedWeek = targetWeek
	return nil
}

var (
	admin    = domain.Actor{UserID: "u-admin", PersonID: "p-admin", IsAdmin: true}
	user     = domain.Actor{UserID: "u-user", PersonID: "p-user", IsAdmin: false}
	fullUser = domain.Actor{UserID: "u-full", PersonID: "p-user", IsFullUser: true}
)

func baseActivity(personID string) *domain.Activity {
	return &domain.Activity{
		Title:    "Atividade de teste",
		Date:     "2026-07-15", // quarta-feira, semana 2026-W29
		PersonID: personID,
		Type:     domain.ActivityTypeImprovement,
		Status:   domain.ActivityStatusPlanned,
	}
}

func TestWeekFromDate(t *testing.T) {
	week, err := domain.WeekFromDate("2026-07-15")
	if err != nil {
		t.Fatal(err)
	}
	if week != "2026-W29" {
		t.Errorf("esperado 2026-W29, veio %s", week)
	}
	if _, err := domain.WeekFromDate("15/07/2026"); err == nil {
		t.Error("formato inválido deveria falhar")
	}
}

func TestCreateUserSoParaSi(t *testing.T) {
	repo := newMockActivityRepo()
	svc := NewActivityService(repo, nil)

	// USER criando para outra pessoa → proibido
	other := baseActivity("p-outra")
	if _, err := svc.CreateActivity(context.Background(), user, other, nil); !errors.Is(err, ErrForbidden) {
		t.Errorf("esperado ErrForbidden, veio %v", err)
	}

	// USER com colaboradores → proibido
	own := baseActivity("p-user")
	if _, err := svc.CreateActivity(context.Background(), user, own, []string{"p-x"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("esperado ErrForbidden para colaboradores, veio %v", err)
	}

	// USER para si → ok, week derivada e position atribuída
	own = baseActivity("p-user")
	created, err := svc.CreateActivity(context.Background(), user, own, nil)
	if err != nil {
		t.Fatalf("criação própria deveria funcionar: %v", err)
	}
	if created[0].Week != "2026-W29" {
		t.Errorf("week derivada errada: %s", created[0].Week)
	}
	if created[0].Position != 0 {
		t.Errorf("position esperada 0, veio %d", created[0].Position)
	}
}

func TestCreateAdminComColaboradoresEmLote(t *testing.T) {
	repo := newMockActivityRepo()
	svc := NewActivityService(repo, nil)

	a := baseActivity("p-admin")
	created, err := svc.CreateActivity(context.Background(), admin, a, []string{"p-c1", "p-c2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 3 {
		t.Fatalf("esperadas 3 atividades (principal + 2 colaboradores), vieram %d", len(created))
	}
	if created[1].PersonID != "p-c1" || created[2].PersonID != "p-c2" {
		t.Error("réplicas com person_id errado")
	}
	if len(repo.created) != 3 {
		t.Error("criação deveria ir em lote único (CreateBatch)")
	}
}

func TestCreateDesvioZeraPlanejado(t *testing.T) {
	repo := newMockActivityRepo()
	svc := NewActivityService(repo, nil)

	a := baseActivity("p-user")
	a.IsDeviation = true
	a.TimePlanned = 4.5
	created, err := svc.CreateActivity(context.Background(), user, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	if created[0].TimePlanned != 0 {
		t.Errorf("desvio deveria zerar time_planned, veio %f", created[0].TimePlanned)
	}
}

func TestUpdateUserPreservaCamposReadOnly(t *testing.T) {
	repo := newMockActivityRepo()
	projID := "proj-1"
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	existing.Week = "2026-W29"
	existing.Type = domain.ActivityTypeProject
	existing.ProjectID = &projID
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)

	incoming := baseActivity("p-user")
	incoming.Type = domain.ActivityTypeTraining // tentativa de troca de tipo
	incoming.ProjectID = nil
	incoming.Title = "Título editado"

	updated, err := svc.UpdateActivity(context.Background(), user, "act-1", incoming)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Type != domain.ActivityTypeProject || updated.ProjectID == nil {
		t.Error("USER não deveria conseguir alterar tipo/projeto")
	}
	if updated.Title != "Título editado" {
		t.Error("USER deveria conseguir editar o título")
	}
}

func TestUpdateUserDataDentroDaSemana(t *testing.T) {
	repo := newMockActivityRepo()
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	existing.Week = "2026-W29"
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)

	// Mesma semana (qua → sex) → permitido
	incoming := baseActivity("p-user")
	incoming.Date = "2026-07-17"
	if _, err := svc.UpdateActivity(context.Background(), user, "act-1", incoming); err != nil {
		t.Fatalf("mover dentro da semana deveria ser permitido: %v", err)
	}

	// Semana seguinte → proibido para USER
	incoming = baseActivity("p-user")
	incoming.Date = "2026-07-20"
	if _, err := svc.UpdateActivity(context.Background(), user, "act-1", incoming); !errors.Is(err, ErrForbidden) {
		t.Errorf("mover para outra semana deveria ser proibido para USER, veio %v", err)
	}
}

func TestUpdateAdminCruzaSemanaERecalculaWeek(t *testing.T) {
	repo := newMockActivityRepo()
	repo.maxPosition = 2
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	existing.Week = "2026-W29"
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)

	incoming := baseActivity("p-user")
	incoming.Date = "2026-07-20" // segunda da semana seguinte
	updated, err := svc.UpdateActivity(context.Background(), admin, "act-1", incoming)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Week != "2026-W30" {
		t.Errorf("week deveria ser recalculada para 2026-W30, veio %s", updated.Week)
	}
	if updated.Position != 3 {
		t.Errorf("position deveria ir para o fim do dia de destino (3), veio %d", updated.Position)
	}
}

func TestUpdateAtividadeDeOutraPessoa(t *testing.T) {
	repo := newMockActivityRepo()
	existing := baseActivity("p-outra")
	existing.ID = "act-1"
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)
	if _, err := svc.UpdateActivity(context.Background(), user, "act-1", baseActivity("p-outra")); !errors.Is(err, ErrForbidden) {
		t.Errorf("USER não pode editar atividade alheia, veio %v", err)
	}
}

func TestDeleteECloneSomenteAdmin(t *testing.T) {
	repo := newMockActivityRepo()
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)

	if err := svc.DeleteActivity(context.Background(), user, "act-1"); !errors.Is(err, ErrForbidden) {
		t.Errorf("delete por USER deveria ser proibido, veio %v", err)
	}
	if _, err := svc.CloneActivity(context.Background(), user, "act-1"); !errors.Is(err, ErrForbidden) {
		t.Errorf("clone por USER deveria ser proibido, veio %v", err)
	}

	cloned, err := svc.CloneActivity(context.Background(), admin, "act-1")
	if err != nil {
		t.Fatal(err)
	}
	if cloned.Title != "Atividade de teste (Cópia)" || cloned.Status != domain.ActivityStatusPlanned {
		t.Errorf("clone inconsistente: %+v", cloned)
	}
	if err := svc.DeleteActivity(context.Background(), admin, "act-1"); err != nil {
		t.Errorf("delete por ADMIN deveria funcionar: %v", err)
	}
}

func TestUserFullPoderesNaPropriaRaia(t *testing.T) {
	repo := newMockActivityRepo()
	own := baseActivity("p-user")
	own.ID = "act-own"
	own.Week = "2026-W29"
	other := baseActivity("p-outra")
	other.ID = "act-other"
	repo.byID["act-own"] = own
	repo.byID["act-other"] = other

	svc := NewActivityService(repo, nil)
	ctx := context.Background()

	// Edita tipo/projeto da própria atividade (USER comum não pode)
	incoming := baseActivity("p-user")
	incoming.Type = domain.ActivityTypeTraining
	updated, err := svc.UpdateActivity(ctx, fullUser, "act-own", incoming)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Type != domain.ActivityTypeTraining {
		t.Error("USER-FULL deveria editar o tipo da própria atividade")
	}

	// Move a própria atividade para outra semana (USER comum não pode)
	if err := svc.MoveAndReorder(ctx, fullUser, "act-own", "2026-07-21", []string{"act-own"}); err != nil {
		t.Errorf("USER-FULL deveria mover cross-week: %v", err)
	}

	// Clona e exclui a própria atividade
	if _, err := svc.CloneActivity(ctx, fullUser, "act-own"); err != nil {
		t.Errorf("USER-FULL deveria clonar a própria atividade: %v", err)
	}
	if err := svc.DeleteActivity(ctx, fullUser, "act-own"); err != nil {
		t.Errorf("USER-FULL deveria excluir a própria atividade: %v", err)
	}

	// Mas nada disso na raia alheia
	if _, err := svc.CloneActivity(ctx, fullUser, "act-other"); !errors.Is(err, ErrForbidden) {
		t.Errorf("clone alheio deveria ser proibido, veio %v", err)
	}
	if err := svc.DeleteActivity(ctx, fullUser, "act-other"); !errors.Is(err, ErrForbidden) {
		t.Errorf("delete alheio deveria ser proibido, veio %v", err)
	}
	if _, err := svc.UpdateActivity(ctx, fullUser, "act-other", baseActivity("p-outra")); !errors.Is(err, ErrForbidden) {
		t.Errorf("update alheio deveria ser proibido, veio %v", err)
	}

	// E não cria para terceiros nem replica para colaboradores
	if _, err := svc.CreateActivity(ctx, fullUser, baseActivity("p-outra"), nil); !errors.Is(err, ErrForbidden) {
		t.Errorf("criar para outro deveria ser proibido, veio %v", err)
	}
	if _, err := svc.CreateActivity(ctx, fullUser, baseActivity("p-user"), []string{"p-x"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("colaboradores deveriam ser proibidos, veio %v", err)
	}
}

func TestConcluirExigeTempoExecutado(t *testing.T) {
	repo := newMockActivityRepo()
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	existing.TimeExecuted = 0
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)
	ctx := context.Background()

	// Concluir sem tempo (nem no payload nem já registrado) → inválido
	if _, err := svc.UpdateStatus(ctx, user, "act-1", domain.ActivityStatusDone, nil); !errors.Is(err, ErrInvalidActivity) {
		t.Errorf("concluir sem tempo deveria falhar, veio %v", err)
	}

	// Concluir informando o tempo → ok, aplica ambos
	exec := 1.5
	updated, err := svc.UpdateStatus(ctx, user, "act-1", domain.ActivityStatusDone, &exec)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != domain.ActivityStatusDone || updated.TimeExecuted != 1.5 {
		t.Errorf("status/tempo inconsistentes: %s %f", updated.Status, updated.TimeExecuted)
	}

	// Reverter para planejada não exige tempo
	if _, err := svc.UpdateStatus(ctx, user, "act-1", domain.ActivityStatusPlanned, nil); err != nil {
		t.Errorf("reverter não deveria exigir tempo: %v", err)
	}

	// Concluir de novo sem payload, mas com tempo já registrado → ok
	if _, err := svc.UpdateStatus(ctx, user, "act-1", domain.ActivityStatusDone, nil); err != nil {
		t.Errorf("concluir com tempo pré-existente deveria funcionar: %v", err)
	}

	// Tempo negativo → inválido
	neg := -1.0
	if _, err := svc.UpdateStatus(ctx, user, "act-1", domain.ActivityStatusDone, &neg); !errors.Is(err, ErrInvalidActivity) {
		t.Errorf("tempo negativo deveria falhar, veio %v", err)
	}
}

func TestReorderSoNaPropriaRaia(t *testing.T) {
	repo := newMockActivityRepo()
	svc := NewActivityService(repo, nil)

	if err := svc.Reorder(context.Background(), user, "p-outra", "2026-07-15", []string{"a"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("reorder de raia alheia deveria ser proibido, veio %v", err)
	}
	if err := svc.Reorder(context.Background(), user, "p-user", "2026-07-15", []string{"a", "b"}); err != nil {
		t.Errorf("reorder da própria raia deveria funcionar: %v", err)
	}
}

func TestMoveAndReorderUserMesmaSemana(t *testing.T) {
	repo := newMockActivityRepo()
	existing := baseActivity("p-user")
	existing.ID = "act-1"
	repo.byID["act-1"] = existing

	svc := NewActivityService(repo, nil)

	// Outra semana → proibido para USER
	err := svc.MoveAndReorder(context.Background(), user, "act-1", "2026-07-21", []string{"act-1"})
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("move cross-week por USER deveria ser proibido, veio %v", err)
	}

	// Mesma semana → ok, week de destino calculada
	if err := svc.MoveAndReorder(context.Background(), user, "act-1", "2026-07-16", []string{"act-1"}); err != nil {
		t.Fatal(err)
	}
	if repo.movedWeek != "2026-W29" || repo.movedTo != "2026-07-16" {
		t.Errorf("move inconsistente: date=%s week=%s", repo.movedTo, repo.movedWeek)
	}

	// ADMIN cruza semana livremente
	if err := svc.MoveAndReorder(context.Background(), admin, "act-1", "2026-07-21", []string{"act-1"}); err != nil {
		t.Fatal(err)
	}
	if repo.movedWeek != "2026-W30" {
		t.Errorf("week de destino do ADMIN errada: %s", repo.movedWeek)
	}
}
