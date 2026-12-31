BEGIN;

INSERT INTO industries (id, name) VALUES (910001, 'QA основное направление'), (910002, 'QA другое направление'), (910003, 'QA без навыков'), (910004, 'QA для архивной заявки');

INSERT INTO skills (id, name) VALUES (910001, 'QA основной навык'), (910002, 'QA второй навык'), (910003, 'QA чужой навык'), (910004, 'QA общий навык');

INSERT INTO industry_skills (industry_id, skill_id) VALUES (910001,910001),(910001,910002),(910001,910004),(910002,910003),(910002,910004),(910004,910001);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920001,'QA','mentor','fixture.mentor@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920001,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920002,'QA','othermentor','fixture.othermentor@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920002,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920003,'QA','services','fixture.services@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920003,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920004,'QA','profile','fixture.profile@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920004,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920005,'QA','avatar','fixture.avatar@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920005,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920006,'QA','notaccepting','fixture.notaccepting@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920006,'Ментор','Помогаю с Go',ARRAY['Go'],FALSE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920007,'QA','archived','fixture.archived@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920007,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920008,'QA','phone','fixture.phone@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee','+79990000002',CURRENT_TIMESTAMP);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920010,'QA','avatar_replace','fixture.avatar_replace@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920010,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,phone_number,created_at) VALUES (920011,'QA','avatar_delete','fixture.avatar_delete@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentor',NULL,CURRENT_TIMESTAMP);

INSERT INTO mentor_profiles (user_id,headline,about,help_topics,accepting_new_clients) VALUES (920011,'Ментор','Помогаю с Go',ARRAY['Go'],TRUE);

UPDATE users SET avatar_key='runner/previous.png' WHERE id IN (920010,920011);

INSERT INTO mentor_services (id,user_id,title,description,sessions_count,session_duration_minutes,price_amount,currency,is_active) VALUES (970001,920003,'Исходная услуга','Для проверок доступа',1,60,0,'RUB',TRUE);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (920009,'QA','application','fixture.application@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO mentor_applications (id,user_id,industry_id,applicant_comment,date_of_birth) VALUES (980001,920009,910001,'Исходная заявка','2000-02-29');

INSERT INTO mentor_application_skills (application_id,skill_id) VALUES (980001,910001);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930001,'QA','expired_offer','fixture.expired_offer@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940001,930001,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950001,940001,920001,930001,'Разбор','План встречи',NULL,NULL,'single',NULL,'pending',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', NULL),NULL);

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970101,940001,920001,'consultation_proposal',950001);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930002,'QA','started_offer','fixture.started_offer@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940002,930002,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950002,940002,920001,930002,'Разбор','План встречи',CURRENT_TIMESTAMP - INTERVAL '25 hours',NULL,'single',NULL,'pending',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', CURRENT_TIMESTAMP - INTERVAL '25 hours'),NULL);

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970102,940002,920001,'consultation_proposal',950002);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930003,'QA','expired_accept','fixture.expired_accept@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940003,930003,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950003,940003,920001,930003,'Разбор','План встречи',NULL,NULL,'single',NULL,'pending',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', NULL),NULL);

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970103,940003,920001,'consultation_proposal',950003);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930004,'QA','auto_completed','fixture.auto_completed@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940004,930004,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950004,940004,920001,930004,'Разбор','План встречи',NULL,NULL,'single',NULL,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', NULL),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970104,940004,920001,'consultation_proposal',950004);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960004,950004,940004,'awaiting_confirmation',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',CURRENT_TIMESTAMP - INTERVAL '26 hours',NULL);

INSERT INTO river_job (state,kind,args,queue,scheduled_at) VALUES ('available','consultation.complete',jsonb_build_object('consultation_id',960004,'awaiting_since',(CURRENT_TIMESTAMP - INTERVAL '26 hours') AT TIME ZONE 'UTC' AT TIME ZONE 'UTC'),'consultations',(CURRENT_TIMESTAMP - INTERVAL '26 hours')+INTERVAL '24 hours');

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930005,'QA','conduct_past','fixture.conduct_past@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940005,930005,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950005,940005,920001,930005,'Разбор','План встречи',CURRENT_TIMESTAMP - INTERVAL '3 hours',60,'single',NULL,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', CURRENT_TIMESTAMP - INTERVAL '3 hours'),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970105,940005,920001,'consultation_proposal',950005);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960005,950005,940005,'scheduled',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',NULL,NULL);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930006,'QA','cancel_past','fixture.cancel_past@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940006,930006,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950006,940006,920001,930006,'Разбор','План встречи',CURRENT_TIMESTAMP - INTERVAL '3 hours',60,'single',NULL,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', CURRENT_TIMESTAMP - INTERVAL '3 hours'),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970106,940006,920001,'consultation_proposal',950006);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960006,950006,940006,'scheduled',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',NULL,NULL);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930007,'QA','confirm_disputed','fixture.confirm_disputed@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940007,930007,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950007,940007,920001,930007,'Разбор','План встречи',NULL,NULL,'single',NULL,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', NULL),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970107,940007,920001,'consultation_proposal',950007);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960007,950007,940007,'disputed',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',CURRENT_TIMESTAMP - INTERVAL '1 hour','Проверка disputed');

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930008,'QA','cancel_goal_past','fixture.cancel_goal_past@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940008,930008,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950008,940008,920001,930008,'Разбор','План встречи',CURRENT_TIMESTAMP - INTERVAL '1 hour',NULL,'goal',NULL,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', CURRENT_TIMESTAMP - INTERVAL '1 hour'),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970108,940008,920001,'consultation_proposal',950008);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960008,950008,940008,'scheduled',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',NULL,NULL);

INSERT INTO users (id,name,last_name,email,password_hash,role,created_at) VALUES (930009,'QA','cancel_series_past','fixture.cancel_series_past@example.org','$argon2id$v=19$m=65536,t=3,p=4$L5BEv4ySoa1jfddbbVKjEA$p/o3xhLHQA/bGPoYKefXqcz18O0f8BwG0OG8xTDjbyU','mentee',CURRENT_TIMESTAMP);

INSERT INTO chats (id,initiator_id,recipient_id) VALUES (940009,930009,920001);

INSERT INTO consultation_offers (id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,consultation_type,sessions_count,status,created_at,expires_at,decided_at) VALUES (950009,940009,920001,930009,'Разбор','План встречи',CURRENT_TIMESTAMP - INTERVAL '1 hour',NULL,'series',5,'accepted',CURRENT_TIMESTAMP - INTERVAL '48 hours',LEAST(CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '24 hours', CURRENT_TIMESTAMP - INTERVAL '1 hour'),CURRENT_TIMESTAMP - INTERVAL '48 hours' + INTERVAL '1 minute');

INSERT INTO chat_messages (id,chat_id,sender_id,type,consultation_offer_id) VALUES (970109,940009,920001,'consultation_proposal',950009);

INSERT INTO consultations (id,offer_id,chat_id,status,created_at,awaiting_since,dispute_reason) VALUES (960009,950009,940009,'scheduled',CURRENT_TIMESTAMP - INTERVAL '48 hours'+INTERVAL '2 minutes',NULL,NULL);

INSERT INTO refresh_sessions (id,user_id,token_hash,expires_at,created_at,last_used_at,device) VALUES (990001,920009,decode('a7043b2d6f682341f405bcc27a19f54ba76bb3c8db4e2813abbe65504c9c764b','hex'),CURRENT_TIMESTAMP-INTERVAL '1 hour',CURRENT_TIMESTAMP-INTERVAL '2 hours',CURRENT_TIMESTAMP-INTERVAL '2 hours','Runner expired');

DO $$
DECLARE table_name TEXT; seq TEXT; max_id BIGINT;
BEGIN
    FOREACH table_name IN ARRAY ARRAY['users','industries','skills','mentor_services','mentor_applications','chats','chat_messages','consultation_offers','consultations','refresh_sessions'] LOOP
        seq := pg_get_serial_sequence('public.' || table_name, 'id');
        EXECUTE format('SELECT max(id) FROM public.%I',table_name) INTO max_id;
        PERFORM setval(seq::regclass,max_id);
    END LOOP;
END;
$$;

COMMIT;
