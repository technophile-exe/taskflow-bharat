-- Seed data for development/testing.
-- The password hash below is for: password123 (bcrypt cost 12)
-- To regenerate: cd backend && make hash PASSWORD=password123
INSERT INTO users (id, name, email, password_hash) VALUES
  ('00000000-0000-0000-0000-000000000001',
   'Test User',
   'test@example.com',
   '$2a$12$VDyJkZguXDFzE9vAJ9YdAeMV8RFk213L/k/s2fbDrVz8SYDKePzaK')
ON CONFLICT (id) DO NOTHING;

INSERT INTO projects (id, name, description, owner_id) VALUES
  ('00000000-0000-0000-0000-000000000002',
   'Sample Project',
   'A sample project for testing.',
   '00000000-0000-0000-0000-000000000001')
ON CONFLICT (id) DO NOTHING;

INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id) VALUES
  ('00000000-0000-0000-0000-000000000003',
   'Design schema', 'Write migrations', 'done', 'high',
   '00000000-0000-0000-0000-000000000002',
   '00000000-0000-0000-0000-000000000001',
   '00000000-0000-0000-0000-000000000001'),
  ('00000000-0000-0000-0000-000000000004',
   'Build REST API', 'Go backend endpoints', 'in_progress', 'high',
   '00000000-0000-0000-0000-000000000002',
   '00000000-0000-0000-0000-000000000001',
   '00000000-0000-0000-0000-000000000001'),
  ('00000000-0000-0000-0000-000000000005',
   'Write tests', 'Integration tests', 'todo', 'medium',
   '00000000-0000-0000-0000-000000000002',
   NULL,
   '00000000-0000-0000-0000-000000000001')
ON CONFLICT (id) DO NOTHING;
