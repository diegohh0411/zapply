-- +goose Up
-- +goose StatementBegin
ALTER TABLE platform.model_settings ADD COLUMN summary_max_output_tokens integer NOT NULL DEFAULT 4096
 CHECK (summary_max_output_tokens > 0);
SET LOCAL ROLE zapply_platform;
CREATE OR REPLACE FUNCTION platform.summary_settings() RETURNS jsonb LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog,platform,pg_temp AS $$
 SELECT jsonb_build_object('model',summary_model,'endpoint',summary_endpoint,'rows',summary_rows,'reasoning_effort',summary_reasoning_effort,'max_output_tokens',summary_max_output_tokens) FROM platform.model_settings WHERE id
$$;
DROP FUNCTION platform.save_summary_settings(text,text,integer,text);
CREATE FUNCTION platform.save_summary_settings(p_model text,p_endpoint text,p_rows integer,p_reasoning_effort text,p_max_output_tokens integer DEFAULT NULL) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,platform,pg_temp AS $$ BEGIN
 PERFORM platform.assert_owner();
 UPDATE platform.model_settings SET summary_model=p_model,summary_endpoint=p_endpoint,
 summary_rows=COALESCE(p_rows,summary_rows),
 summary_reasoning_effort=p_reasoning_effort,
 summary_max_output_tokens=COALESCE(p_max_output_tokens,summary_max_output_tokens) WHERE id;
 UPDATE public.cv_summary SET dirty=true,changed_at=now();
 END $$;
REVOKE EXECUTE ON FUNCTION platform.save_summary_settings(text,text,integer,text,integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION platform.save_summary_settings(text,text,integer,text,integer) TO zapply_app;
RESET ROLE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SET LOCAL ROLE zapply_platform;
CREATE OR REPLACE FUNCTION platform.summary_settings() RETURNS jsonb LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog,platform,pg_temp AS $$
 SELECT jsonb_build_object('model',summary_model,'endpoint',summary_endpoint,'rows',summary_rows,'reasoning_effort',summary_reasoning_effort) FROM platform.model_settings WHERE id
$$;
DROP FUNCTION platform.save_summary_settings(text,text,integer,text,integer);
CREATE FUNCTION platform.save_summary_settings(p_model text,p_endpoint text,p_rows integer,p_reasoning_effort text) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,platform,pg_temp AS $$ BEGIN
 PERFORM platform.assert_owner();
 UPDATE platform.model_settings SET summary_model=p_model,summary_endpoint=p_endpoint,
 summary_rows=COALESCE(p_rows,summary_rows),
 summary_reasoning_effort=p_reasoning_effort WHERE id;
 UPDATE public.cv_summary SET dirty=true,changed_at=now();
 END $$;
REVOKE EXECUTE ON FUNCTION platform.save_summary_settings(text,text,integer,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION platform.save_summary_settings(text,text,integer,text) TO zapply_app;
UPDATE public.cv_summary SET dirty=true,changed_at=now();
RESET ROLE;
ALTER TABLE platform.model_settings DROP COLUMN summary_max_output_tokens;
-- +goose StatementEnd
