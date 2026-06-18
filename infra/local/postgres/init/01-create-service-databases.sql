SELECT 'CREATE DATABASE user_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'user_service')\gexec
SELECT 'CREATE DATABASE listing_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'listing_service')\gexec
SELECT 'CREATE DATABASE media_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'media_service')\gexec
SELECT 'CREATE DATABASE tour_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'tour_service')\gexec
SELECT 'CREATE DATABASE reconstruction_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'reconstruction_service')\gexec
SELECT 'CREATE DATABASE walking_point_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'walking_point_service')\gexec
SELECT 'CREATE DATABASE ai_metadata_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'ai_metadata_service')\gexec
SELECT 'CREATE DATABASE search_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'search_service')\gexec
SELECT 'CREATE DATABASE lead_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'lead_service')\gexec
SELECT 'CREATE DATABASE payment_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'payment_service')\gexec
SELECT 'CREATE DATABASE verification_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'verification_service')\gexec
SELECT 'CREATE DATABASE notification_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'notification_service')\gexec
SELECT 'CREATE DATABASE admin_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'admin_service')\gexec
SELECT 'CREATE DATABASE analytics_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'analytics_service')\gexec
SELECT 'CREATE DATABASE document_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'document_service')\gexec
SELECT 'CREATE DATABASE billing_service OWNER realestate'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'billing_service')\gexec

