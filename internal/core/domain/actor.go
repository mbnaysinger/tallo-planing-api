package domain

// Actor representa quem executa a ação, extraído dos claims do JWT emitido pelo nayz-auth.
// A autorização de negócio (ownership, semana, role) é decidida nos services a partir dele.
type Actor struct {
	UserID   string
	PersonID string
	Name     string
	IsAdmin  bool
}

// CanActOn indica se o ator pode operar sobre a raia de uma pessoa:
// ADMIN alcança qualquer raia; USER apenas a própria.
func (a Actor) CanActOn(personID string) bool {
	return a.IsAdmin || (a.PersonID != "" && a.PersonID == personID)
}
