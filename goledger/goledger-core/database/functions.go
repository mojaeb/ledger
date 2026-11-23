package database

const (
	ReorderFuncStr = `
			create or replace function reorder_journals(book_id integer, tenant_id integer)
			returns int
			language plpgsql
			as

			$$
			declare
			  result integer;
			   row_count integer = 1;
			   _curs refcursor;
			   rec_journal   record;
			begin
			  OPEN _curs FOR EXECUTE 'select id, seq
					   from ' || concat('tenant_', tenant_id,'.journals') ||' where deleted_at is null and book_id = ' || book_id || ' order by datetime, id ' FOR UPDATE;
			  loop
				-- fetch row into the rec_journal
				  fetch _curs into rec_journal;
				-- exit when no more row to fetch
				  exit when not found;
				  EXECUTE 'UPDATE ' ||  concat('tenant_', tenant_id,'.journals')  ||' SET seq =' || row_count ||' WHERE id=' || rec_journal.id;
				  row_count:= row_count +1;
			  end loop;

			   -- close the cursor
			  close _curs;
			  return row_count;
			end;
			$$;
			`
)
