-- +migrate Up
-- Seed common gym exercise templates

INSERT INTO exercise_templates (
  id,
  name,
  description,
  link,
  primary_muscle_groups,
  secondary_muscle_groups,
  equipments,
  created_at,
  updated_at
) VALUES

-- CHEST
(
  gen_random_uuid(),
  'Barbell Bench Press',
  'Compound chest exercise performed lying on a flat bench pressing a barbell upward',
  'https://example.com/barbell-bench-press',
  ARRAY['chest']::text[],
  ARRAY['shoulders', 'triceps']::text[],
  ARRAY['barbell', 'other']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Incline Dumbbell Press',
  'Chest press on an incline bench using dumbbells',
  'https://example.com/incline-dumbbell-press',
  ARRAY['chest']::text[],
  ARRAY['shoulders', 'triceps']::text[],
  ARRAY['dumbbell', 'other']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Cable Fly',
  'Isolation chest exercise using cable machine',
  'https://example.com/cable-fly',
  ARRAY['chest']::text[],
  ARRAY['shoulders']::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),

-- BACK
(
  gen_random_uuid(),
  'Pull-ups',
  'Bodyweight exercise pulling yourself up to a bar until chin clears it',
  'https://example.com/pull-ups',
  ARRAY['lats']::text[],
  ARRAY['biceps', 'upper_back']::text[],
  ARRAY['other']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Lat Pulldown',
  'Vertical pulling exercise on machine targeting lats',
  'https://example.com/lat-pulldown',
  ARRAY['lats']::text[],
  ARRAY['biceps', 'upper_back']::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Barbell Row',
  'Bent-over rowing movement using a barbell',
  'https://example.com/barbell-row',
  ARRAY['upper_back', 'lats']::text[],
  ARRAY['biceps', 'lower_back']::text[],
  ARRAY['barbell']::text[],
  NOW(),
  NOW()
),

-- LEGS
(
  gen_random_uuid(),
  'Barbell Squat',
  'Fundamental leg exercise with barbell on upper back',
  'https://example.com/barbell-squat',
  ARRAY['quadriceps']::text[],
  ARRAY['glutes', 'hamstrings', 'lower_back']::text[],
  ARRAY['barbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Leg Press',
  'Machine-based leg pressing movement',
  'https://example.com/leg-press',
  ARRAY['quadriceps']::text[],
  ARRAY['glutes', 'hamstrings']::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Walking Lunges',
  'Dynamic leg exercise stepping forward into lunges',
  'https://example.com/walking-lunges',
  ARRAY['quadriceps']::text[],
  ARRAY['glutes', 'hamstrings']::text[],
  ARRAY['dumbbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Standing Calf Raise',
  'Isolation exercise for calf muscles',
  'https://example.com/calf-raises',
  ARRAY['calves']::text[],
  ARRAY[]::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),

-- SHOULDERS
(
  gen_random_uuid(),
  'Dumbbell Shoulder Press',
  'Overhead pressing movement with dumbbells targeting shoulders',
  'https://example.com/dumbbell-shoulder-press',
  ARRAY['shoulders']::text[],
  ARRAY['triceps', 'traps']::text[],
  ARRAY['dumbbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Lateral Raises',
  'Isolation movement lifting dumbbells to the side',
  'https://example.com/lateral-raises',
  ARRAY['shoulders']::text[],
  ARRAY[]::text[],
  ARRAY['dumbbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Face Pull',
  'Rear-delt and shoulder health exercise using cables',
  'https://example.com/face-pull',
  ARRAY['shoulders']::text[],
  ARRAY['upper_back', 'traps']::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),

-- ARMS
(
  gen_random_uuid(),
  'Barbell Bicep Curl',
  'Classic arm exercise curling a barbell',
  'https://example.com/barbell-curl',
  ARRAY['biceps']::text[],
  ARRAY['forearms']::text[],
  ARRAY['barbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Dumbbell Hammer Curl',
  'Neutral-grip bicep curl with dumbbells',
  'https://example.com/hammer-curl',
  ARRAY['biceps']::text[],
  ARRAY['forearms']::text[],
  ARRAY['dumbbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Tricep Pushdown',
  'Cable-based tricep isolation exercise',
  'https://example.com/tricep-pushdown',
  ARRAY['triceps']::text[],
  ARRAY['forearms']::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Skull Crushers',
  'Lying tricep extension with barbell',
  'https://example.com/skull-crushers',
  ARRAY['triceps']::text[],
  ARRAY[]::text[],
  ARRAY['barbell', 'other']::text[],
  NOW(),
  NOW()
),

-- CORE
(
  gen_random_uuid(),
  'Plank',
  'Core stabilization exercise holding push-up position on forearms',
  'https://example.com/plank',
  ARRAY['abdominals']::text[],
  ARRAY['lower_back']::text[],
  ARRAY['none']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Hanging Leg Raises',
  'Core exercise lifting legs while hanging from bar',
  'https://example.com/hanging-leg-raises',
  ARRAY['abdominals']::text[],
  ARRAY['forearms']::text[],
  ARRAY['other']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Cable Crunch',
  'Weighted crunch using cable machine',
  'https://example.com/cable-crunch',
  ARRAY['abdominals']::text[],
  ARRAY[]::text[],
  ARRAY['machine']::text[],
  NOW(),
  NOW()
),

-- FULL BODY / CONDITIONING
(
  gen_random_uuid(),
  'Deadlift',
  'Compound full-body movement lifting barbell from floor',
  'https://example.com/deadlift',
  ARRAY['hamstrings', 'lower_back']::text[],
  ARRAY['glutes', 'upper_back', 'traps', 'quadriceps']::text[],
  ARRAY['barbell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'Kettlebell Swing',
  'Explosive hip hinge movement using kettlebell',
  'https://example.com/kettlebell-swing',
  ARRAY['glutes']::text[],
  ARRAY['hamstrings', 'lower_back', 'abdominals']::text[],
  ARRAY['kettlebell']::text[],
  NOW(),
  NOW()
),
(
  gen_random_uuid(),
  'TRX Rows',
  'Suspension-based rowing exercise',
  'https://example.com/trx-rows',
  ARRAY['upper_back']::text[],
  ARRAY['biceps', 'lats']::text[],
  ARRAY['suspension']::text[],
  NOW(),
  NOW()
);
