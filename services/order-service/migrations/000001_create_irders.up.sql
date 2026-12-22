CREATE TABLE IF NOT EXISTS orders(
    id SERIAL PRIMARY KEY,
    project_id INTEGER NOT NULL,
    material TEXT NOT NULL,
    quantity DOUBLE PRECISION NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_project_id ON orders(project_id);