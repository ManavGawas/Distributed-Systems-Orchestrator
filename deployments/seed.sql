-- 1. Insert the parent workflow with the exact ID we need
-- (ON CONFLICT DO NOTHING ensures it doesn't crash if it already exists)
INSERT INTO workflows (id, name) 
VALUES ('3c7ffe87-e3b9-46af-a5d4-a78bdf8bb8cd', 'Test Payment Flow')
ON CONFLICT (id) DO NOTHING;

-- 2. Insert the child task
INSERT INTO tasks (workflow_id, task_type, payload) 
VALUES (
    '3c7ffe87-e3b9-46af-a5d4-a78bdf8bb8cd', 
    'charge_card', 
    '{"customer": "syncora_corp", "amount": 50000}'
);