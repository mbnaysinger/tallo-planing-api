package domain

// Actor representa quem executa a ação, extraído dos claims do JWT emitido pelo nayz-auth.
// A autorização de negócio (ownership, semana, role) é decidida nos services a partir dele.
type Actor struct {
	UserID     string
	PersonID   string
	Name       string
	IsAdmin    bool
	IsFullUser bool // role USER-FULL: poderes de ADMIN restritos à própria raia
}

// CanActOn indica se o ator pode operar sobre a raia de uma pessoa:
// ADMIN alcança qualquer raia; USER/USER-FULL apenas a própria.
func (a Actor) CanActOn(personID string) bool {
	return a.IsAdmin || (a.PersonID != "" && a.PersonID == personID)
}

// FullPowers indica se o ator opera sem as restrições do USER comum
// (tipo/projeto read-only, movimentação limitada à própria semana, clonar/excluir).
// O escopo de raia continua sendo decidido por CanActOn.
func (a Actor) FullPowers() bool {
	return a.IsAdmin || a.IsFullUser
}
