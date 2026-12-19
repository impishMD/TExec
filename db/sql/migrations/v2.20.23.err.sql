{{if .Mysql}}
drop index task__output_debug_idx on task__output;
{{else}}
drop index if exists task__output_debug_idx;
{{end}}
alter table task__output drop column is_debug;
