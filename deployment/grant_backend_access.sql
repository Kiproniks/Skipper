\if :{?backend_role}
\else
    \set backend_role skipper
\endif

GRANT CONNECT ON DATABASE :"database" TO :"backend_role";
GRANT USAGE ON SCHEMA public TO :"backend_role";

GRANT SELECT ON ALL TABLES IN SCHEMA public TO :"backend_role";
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public
    GRANT SELECT ON TABLES TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE
    public.users, public.skills, public.mentor_profiles, public.mentor_services
TO :"backend_role";

GRANT INSERT ON TABLE public.industries, public.chats, public.chat_messages TO :"backend_role";
GRANT UPDATE (recipient_opened_at, initiator_hidden_at, recipient_hidden_at) ON TABLE public.chats TO :"backend_role";
GRANT INSERT, UPDATE ON TABLE public.chat_read_states TO :"backend_role";
GRANT INSERT, DELETE ON TABLE public.websocket_tickets TO :"backend_role";

GRANT INSERT, UPDATE, DELETE ON TABLE
    public.refresh_sessions, public.mentor_applications
TO :"backend_role";

GRANT INSERT, DELETE ON TABLE
    public.mentor_application_skills, public.mentor_profile_industries,
    public.mentor_profile_skills, public.mentor_work_experience
TO :"backend_role";

GRANT USAGE ON SEQUENCE
    public.users_id_seq, public.refresh_sessions_id_seq, public.industries_id_seq,
    public.skills_id_seq, public.mentor_services_id_seq, public.mentor_work_experience_id_seq,
    public.mentor_applications_id_seq, public.chats_id_seq, public.chat_messages_id_seq
TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.consultation_offers, public.consultations TO :"backend_role";
GRANT USAGE ON SEQUENCE public.consultation_offers_id_seq, public.consultations_id_seq TO :"backend_role";

GRANT INSERT, UPDATE, DELETE ON TABLE
    public.river_job, public.river_leader, public.river_queue, public.river_notification
TO :"backend_role";
GRANT USAGE ON SEQUENCE public.river_job_id_seq, public.river_notification_id_seq TO :"backend_role";

GRANT INSERT ON TABLE public.reviews TO :"backend_role";
GRANT USAGE ON SEQUENCE public.reviews_id_seq TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.articles TO :"backend_role";
GRANT USAGE ON SEQUENCE public.articles_id_seq TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.file_uploads, public.stored_files TO :"backend_role";
GRANT INSERT, DELETE ON TABLE public.mentor_application_attachments TO :"backend_role";
GRANT USAGE ON SEQUENCE public.stored_files_id_seq TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.help_requests TO :"backend_role";
GRANT USAGE ON SEQUENCE public.help_requests_id_seq TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.disputes TO :"backend_role";
GRANT INSERT ON TABLE public.dispute_chats, public.chat_message_attachments TO :"backend_role";
GRANT USAGE ON SEQUENCE public.disputes_id_seq TO :"backend_role";

GRANT UPDATE (id) ON TABLE public.reviews TO :"backend_role";
GRANT UPDATE (rating, text, deleted_at) ON TABLE public.reviews TO :"backend_role";

GRANT INSERT, UPDATE ON TABLE public.reports TO :"backend_role";
GRANT INSERT, UPDATE, DELETE ON TABLE public.user_notifications TO :"backend_role";
GRANT USAGE ON SEQUENCE public.reports_id_seq, public.user_notifications_id_seq TO :"backend_role";
