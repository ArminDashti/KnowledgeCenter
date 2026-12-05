INSERT INTO quizzes (id, name, slug, category, description)
VALUES
    ('10000000-0000-4000-8000-000000000001', 'C#', 'csharp', 'Language', 'Core C# language fundamentals'),
    ('10000000-0000-4000-8000-000000000002', '.NET', 'dotnet', 'Platform', 'ASP.NET Core and .NET platform'),
    ('10000000-0000-4000-8000-000000000003', 'Python', 'python', 'Language', 'Python language and standard library'),
    ('10000000-0000-4000-8000-000000000004', 'SQL Server', 'sql-server', 'Database', 'T-SQL and SQL Server concepts'),
    ('10000000-0000-4000-8000-000000000005', 'JavaScript', 'js', 'Language', 'Modern JavaScript language fundamentals'),
    ('10000000-0000-4000-8000-000000000006', 'AI & Agents', 'ai-agents', 'AI', 'Artificial intelligence, LLMs, and AI agent concepts')
ON CONFLICT (slug) DO NOTHING;
