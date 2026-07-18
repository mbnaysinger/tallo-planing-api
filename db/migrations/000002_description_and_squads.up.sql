-- A descrição deixa de ser específica do Jira e passa a ser texto livre em Markdown (sem limite).
ALTER TABLE activities RENAME COLUMN jira_desc TO description;

-- Squads: conceito de domínio do planejamento (membros referenciam pessoas do nayz-auth).
CREATE TABLE squads (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE squad_members (
    squad_id UUID NOT NULL REFERENCES squads(id) ON DELETE CASCADE,
    person_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (squad_id, person_id)
);

-- Índices para as consultas do board (semana e raia pessoa/dia).
CREATE INDEX idx_activities_week ON activities (week);
CREATE INDEX idx_activities_person_date ON activities (person_id, date, position);
