-- Seed initial trainer tags (idempotent via ON CONFLICT)

-- Training Type
INSERT INTO trainer_tags (id, slug, name_en, name_hr, category, sort_order) VALUES
    (gen_random_uuid(), 'personal-training', 'Personal training', 'Osobni trening', 'training_type', 1),
    (gen_random_uuid(), 'group-classes', 'Group classes', 'Grupni treninzi', 'training_type', 2),
    (gen_random_uuid(), 'online-coaching', 'Online coaching', 'Online coaching', 'training_type', 3),
    (gen_random_uuid(), 'hybrid', 'Hybrid', 'Hibridni', 'training_type', 4)
ON CONFLICT (slug) DO NOTHING;

-- Specialty
INSERT INTO trainer_tags (id, slug, name_en, name_hr, category, sort_order) VALUES
    (gen_random_uuid(), 'strength-conditioning', 'Strength & conditioning', 'Snaga i kondicija', 'specialty', 1),
    (gen_random_uuid(), 'yoga', 'Yoga', 'Yoga', 'specialty', 2),
    (gen_random_uuid(), 'pilates', 'Pilates', 'Pilates', 'specialty', 3),
    (gen_random_uuid(), 'crossfit', 'CrossFit', 'CrossFit', 'specialty', 4),
    (gen_random_uuid(), 'calisthenics', 'Calisthenics', 'Kalisthenika', 'specialty', 5),
    (gen_random_uuid(), 'hiit', 'HIIT', 'HIIT', 'specialty', 6),
    (gen_random_uuid(), 'powerlifting', 'Powerlifting', 'Powerlifting', 'specialty', 7),
    (gen_random_uuid(), 'olympic-weightlifting', 'Olympic weightlifting', 'Olimpijsko dizanje utega', 'specialty', 8),
    (gen_random_uuid(), 'boxing-mma', 'Boxing / MMA', 'Boks / MMA', 'specialty', 9),
    (gen_random_uuid(), 'swimming', 'Swimming', 'Plivanje', 'specialty', 10),
    (gen_random_uuid(), 'running-endurance', 'Running / Endurance', 'Trčanje / Izdržljivost', 'specialty', 11)
ON CONFLICT (slug) DO NOTHING;

-- Population
INSERT INTO trainer_tags (id, slug, name_en, name_hr, category, sort_order) VALUES
    (gen_random_uuid(), 'beginners', 'Beginners', 'Početnici', 'population', 1),
    (gen_random_uuid(), 'athletes', 'Athletes', 'Sportaši', 'population', 2),
    (gen_random_uuid(), 'seniors', 'Seniors', 'Seniori', 'population', 3),
    (gen_random_uuid(), 'pre-postnatal', 'Pre/postnatal', 'Prenatalni/postnatalni', 'population', 4),
    (gen_random_uuid(), 'youth', 'Youth', 'Mladi', 'population', 5),
    (gen_random_uuid(), 'rehabilitation', 'Rehabilitation', 'Rehabilitacija', 'population', 6)
ON CONFLICT (slug) DO NOTHING;

-- Goal
INSERT INTO trainer_tags (id, slug, name_en, name_hr, category, sort_order) VALUES
    (gen_random_uuid(), 'weight-loss', 'Weight loss', 'Gubitak težine', 'goal', 1),
    (gen_random_uuid(), 'muscle-building', 'Muscle building', 'Izgradnja mišića', 'goal', 2),
    (gen_random_uuid(), 'flexibility', 'Flexibility', 'Fleksibilnost', 'goal', 3),
    (gen_random_uuid(), 'sport-performance', 'Sport performance', 'Sportska izvedba', 'goal', 4),
    (gen_random_uuid(), 'general-fitness', 'General fitness', 'Opća kondicija', 'goal', 5),
    (gen_random_uuid(), 'competition-prep', 'Competition prep', 'Priprema za natjecanje', 'goal', 6)
ON CONFLICT (slug) DO NOTHING;
