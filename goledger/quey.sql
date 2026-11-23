
set search_path = tenant_2;
select  COALESCE(t1.account_id, t2.account_id) as account_id,
		COALESCE(t1.account_code, t2.account_code) as account_code, COALESCE(t1.account_name, t2.account_name) as account_name,
        COALESCE(t1.debits,0) as opening_debits,  COALESCE(t1.credits,0) as opening_credits,  COALESCE(t2.debits,0) as debits,  COALESCE(t2.credits,0) as credits,
	    COALESCE (COALESCE(t1.credits,0) + COALESCE(t2.credits,0)) - COALESCE(COALESCE(t1.debits,0) + COALESCE(t2.debits,0))  as balance

from
	(select t.general_account_id as account_id,  a.code as account_code, a.name as account_name, sum(t.debit) as debits, sum(t.credit) as credits
	 from transactions t join journals j on j.id = t.journal_id
	 join accounts a on a.id = t.general_account_id
	 where j.type=1
	 group by  t.general_account_id, a.code, a.name) t1

        full outer join

		(select t.general_account_id as account_id, a.code as account_code, a.name as account_name,  sum(t.debit) as debits, sum(t.credit) as credits
		 from transactions t join journals j on j.id = t.journal_id
		 join accounts a on a.id = t.general_account_id
		  where j.type !=1
		 group by  t.general_account_id , a.code, a.name) t2
		on
            t2.account_id = t1.account_id