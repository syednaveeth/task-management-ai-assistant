INSERT INTO tasks (id, title, description, assigned_to, priority, status, due_date, created_at, updated_at)
VALUES
    (
        '11111111-1111-1111-1111-111111111101',
        'Improve API response time',
        'Customers reported that the analytics dashboard takes more than 10 seconds to load when accessing large datasets.',
        'John',
        'High',
        'In Progress',
        CURRENT_DATE + INTERVAL '2 days',
        NOW() - INTERVAL '3 days',
        NOW() - INTERVAL '1 day'
    ),
    (
        '11111111-1111-1111-1111-111111111102',
        'Patch JWT token refresh vulnerability',
        'Security audit flagged missing token rotation on refresh endpoint. Needs immediate fix and regression tests.',
        'Priya',
        'Critical',
        'Open',
        CURRENT_DATE - INTERVAL '2 days',
        NOW() - INTERVAL '6 days',
        NOW() - INTERVAL '2 days'
    ),
    (
        '11111111-1111-1111-1111-111111111103',
        'Add CSV export for monthly reports',
        'Allow operations managers to download filtered task reports as CSV files.',
        'John',
        'Medium',
        'Open',
        CURRENT_DATE + INTERVAL '5 days',
        NOW() - INTERVAL '2 days',
        NOW() - INTERVAL '2 days'
    ),
    (
        '11111111-1111-1111-1111-111111111104',
        'Fix mobile navbar overlap on Safari',
        'Dropdown menu clips behind the main table header on smaller iOS viewports.',
        'Alex',
        'Low',
        'Completed',
        CURRENT_DATE - INTERVAL '5 days',
        NOW() - INTERVAL '8 days',
        NOW() - INTERVAL '4 days'
    ),
    (
        '11111111-1111-1111-1111-111111111105',
        'Set up automated nightly database backups',
        'Configure encrypted Postgres snapshots and test restoration into staging environment.',
        'Priya',
        'High',
        'In Progress',
        CURRENT_DATE - INTERVAL '1 day',
        NOW() - INTERVAL '4 days',
        NOW() - INTERVAL '1 day'
    )
ON CONFLICT (id) DO NOTHING;
