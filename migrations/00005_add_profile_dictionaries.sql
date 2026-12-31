-- +goose Up
CREATE TABLE IF NOT EXISTS public.industries (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,

    CONSTRAINT chk_industries_name_not_blank
        CHECK (name ~ '[^[:space:]]')
);

CREATE TABLE IF NOT EXISTS public.skills (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    synonyms TEXT[] NOT NULL DEFAULT '{}'::TEXT[],

    CONSTRAINT chk_skills_name_not_blank
        CHECK (name ~ '[^[:space:]]')
);

CREATE TABLE IF NOT EXISTS public.industry_skills (
    industry_id BIGINT NOT NULL,
    skill_id BIGINT NOT NULL,
    PRIMARY KEY (industry_id, skill_id),

    CONSTRAINT fk_industry_skills_industry
        FOREIGN KEY (industry_id) REFERENCES public.industries (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_industry_skills_skill
        FOREIGN KEY (skill_id) REFERENCES public.skills (id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_industry_skills_skill_id
    ON public.industry_skills (skill_id);

CREATE TABLE IF NOT EXISTS public.mentor_profile_skills (
    user_id BIGINT NOT NULL,
    skill_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, skill_id),

    CONSTRAINT fk_mentor_profile_skills_profile
        FOREIGN KEY (user_id) REFERENCES public.mentor_profiles (user_id)
        ON DELETE CASCADE,
    CONSTRAINT fk_mentor_profile_skills_skill
        FOREIGN KEY (skill_id) REFERENCES public.skills (id)
);

CREATE INDEX IF NOT EXISTS idx_mentor_profile_skills_skill_id
    ON public.mentor_profile_skills (skill_id);

CREATE TABLE IF NOT EXISTS public.mentor_profile_industries (
    user_id BIGINT NOT NULL,
    industry_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, industry_id),

    CONSTRAINT fk_mentor_profile_industries_profile
        FOREIGN KEY (user_id) REFERENCES public.mentor_profiles (user_id)
        ON DELETE CASCADE,
    CONSTRAINT fk_mentor_profile_industries_industry
        FOREIGN KEY (industry_id) REFERENCES public.industries (id)
);

CREATE INDEX IF NOT EXISTS idx_mentor_profile_industries_industry_id
    ON public.mentor_profile_industries (industry_id);

CREATE TABLE IF NOT EXISTS public.mentor_work_experience (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    company_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    description TEXT,
    sort_order INTEGER NOT NULL,

    CONSTRAINT fk_mentor_work_experience_profile
        FOREIGN KEY (user_id) REFERENCES public.mentor_profiles (user_id)
        ON DELETE CASCADE,
    CONSTRAINT chk_mentor_work_experience_company_not_blank
        CHECK (company_name ~ '[^[:space:]]'),
    CONSTRAINT chk_mentor_work_experience_position_not_blank
        CHECK (position ~ '[^[:space:]]'),
    CONSTRAINT chk_mentor_work_experience_start_month
        CHECK (isfinite(start_date) AND EXTRACT(DAY FROM start_date) = 1),
    CONSTRAINT chk_mentor_work_experience_end_month
        CHECK (end_date IS NULL OR (isfinite(end_date) AND EXTRACT(DAY FROM end_date) = 1)),
    CONSTRAINT chk_mentor_work_experience_period
        CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT chk_mentor_work_experience_description_length
        CHECK (char_length(description) <= 3000),
    CONSTRAINT chk_mentor_work_experience_sort_order
        CHECK (sort_order >= 0),
    CONSTRAINT uni_mentor_work_experience_sort_order
        UNIQUE (user_id, sort_order)
);

-- +goose Down
DROP TABLE IF EXISTS public.mentor_work_experience;
DROP TABLE IF EXISTS public.mentor_profile_industries;
DROP TABLE IF EXISTS public.mentor_profile_skills;
DROP TABLE IF EXISTS public.industry_skills;
DROP TABLE IF EXISTS public.skills;
DROP TABLE IF EXISTS public.industries;
