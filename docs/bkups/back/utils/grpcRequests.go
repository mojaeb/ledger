package utils

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/balancesheet"
	"goledger/protos/generalJournal"
	"goledger/protos/journaldetails"
	"goledger/protos/journalslist"
	"goledger/protos/profitAndLoss"
	"goledger/protos/trialbalance"
	"goledger/protos/turnover"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

const (
	PrintServerAddr = ":9000"
)

func GetReportServerAddress() string {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}
	return addr
}

func GetBalanceSheetPdfReport(balanceSheetRequest *dtos.BalanceSheetDTO) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	var opts []grpc.DialOption
	opts = append(opts, grpc.WithInsecure())
	conn, err := grpc.Dial(addr, opts...)

	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := balancesheet.NewBalanceSheeterClient(conn)

	bc := balancesheet.BalanceSheet{}

	for _, asset := range balanceSheetRequest.Assets {
		assetModel := balancesheet.AccountDTO{
			AccountName: asset.AccountName,
			AccountCode: asset.AccountCode,
			GroupName:   asset.GroupName,
			Balance:     asset.Balance,
			GroupId:     int32(asset.GroupId),
		}

		bc.Assets = append(bc.Assets, &assetModel)
	}

	for _, liability := range balanceSheetRequest.Liabilities {
		liabilityModel := balancesheet.AccountDTO{
			AccountName: liability.AccountName,
			AccountCode: liability.AccountCode,
			GroupName:   liability.GroupName,
			Balance:     liability.Balance,
			GroupId:     int32(liability.GroupId),
		}
		bc.Liabilities = append(bc.Liabilities, &liabilityModel)
	}

	for _, equitiy := range balanceSheetRequest.StockHolderEquities {
		equitiyModel := balancesheet.AccountDTO{
			AccountName: equitiy.AccountName,
			AccountCode: equitiy.AccountCode,
			GroupName:   equitiy.GroupName,
			Balance:     equitiy.Balance,
			GroupId:     int32(equitiy.GroupId),
		}
		bc.Equities = append(bc.Equities, &equitiyModel)
	}

	bc.CompanyName = balanceSheetRequest.Tenant.Name

	bc.CurrencyFormat = balanceSheetRequest.Tenant.Setting.BusinessCurrency

	bc.LimitMessage = fmt.Sprintf("%s محدود به تاریخ", ptime.New(balanceSheetRequest.Datetime).Format(config.JalaliDateTimeFormat))
	bc.Datetime = ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)
	stream, err := c.GetBalanceSheetRender(context.Background(), &bc)

	if err != nil {
		Log("error", err.Error())
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err
}

func GetTrialBalancePdfReport(trialBalanceRequest dtos.TrialBalanceReportDTO, level int, id int, tenant models.Tenant) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := trialbalance.NewTrialBalancerClient(conn)

	tb := trialbalance.TrialBalance{}

	//j, _ := json.Marshal(trialBalanceRequest)
	//e := json.Unmarshal(j, &tb)
	//if e != nil {
	//	Log("error", e.Error())
	//	return nil, err
	//}

	for _, account := range trialBalanceRequest.Accounts {

		ac := &trialbalance.TrialBalanceAccountDTO{
			AccountCode:          int32(account.AccountCode),
			AccountName:          account.AccountName,
			Debits:               account.Debits,
			Credits:              account.Credits,
			Balance:              account.Balance,
			OpeningCreditBalance: account.OpeningCredits,
			OpeningDebitBalance:  account.OpeningDebits,
			OpeningBalance:       account.OpeningBalance,
		}

		tb.Accounts = append(tb.Accounts, ac)
	}

	tb.CompanyName = trialBalanceRequest.Tenant.Name
	tb.DefiniteAccountName = trialBalanceRequest.DefiniteAccountName
	tb.AccountGroupName = trialBalanceRequest.AccountGroupName
	tb.RootAccountName = trialBalanceRequest.RootAccountName
	tb.IsSixColumn = trialBalanceRequest.IsSixColumn

	fromDate := trialBalanceRequest.FromDate
	toDate := trialBalanceRequest.ToDate

	if fromDate != nil {
		pt := ptime.New(*fromDate).Format(config.JalaliDateTimeFormat)
		tb.FromDate = pt
	}
	if toDate != nil {
		pt := ptime.New(*toDate).Format(config.JalaliDateTimeFormat)
		tb.ToDate = pt
	}

	if trialBalanceRequest.FromAccountCode != nil && *trialBalanceRequest.FromAccountCode != 0 {
		tb.FromAccountCode = fmt.Sprintf("%d", trialBalanceRequest.FromAccountCode)
	}

	if trialBalanceRequest.ToAccountCode != nil && *trialBalanceRequest.ToAccountCode != 0 {
		tb.ToAccountCode = fmt.Sprintf("%d", trialBalanceRequest.ToAccountCode)
	}

	tb.ReportDatetime = ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)
	tb.LimitMessage = "گزارش مرور حساب"
	tb.Currency = tenant.Setting.BusinessCurrency

	if level > -1 && id == 0 {
		fmt.Println(level)
		switch level {
		case 0:
			tb.Level = "گروه حساب"
			break
		case 1:
			tb.Level = "حساب کل"
			break
		case 2:
			tb.Level = "حساب معین"
			break
		case 3:
			tb.Level = "حساب تفصیلی"
			break
		}
	}
	if level > -1 && id != 0 {
		switch level {
		case 1:
			tb.Level = "گروه حساب"
			break
		case 2:
			tb.Level = "حساب کل"
			break
		case 3:
			tb.Level = "حساب معین"
			break
		}
	}

	if trialBalanceRequest.IsSixColumn {
		tb.LimitMessage = fmt.Sprintf("سطح گزارش: %s", tb.Level)
	}

	stream, err := c.GetTrialBalanceRender(context.Background(), &tb)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetJournlasListPdfReport(request dtos.JournalsListReportDTO, tenant models.Tenant) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := journalslist.NewJournalsListerClient(conn)

	jList := journalslist.JournalsList{}
	jList.LimitMessage = "گزارش لیست اسناد"
	jList.Datetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	jList.Currency = tenant.Setting.BusinessCurrency

	for x := range request.Journals {
		rj := request.Journals[x]
		journal := journalslist.Journal{
			Id:           int64(rj.ID),
			Seq:          int32(rj.Seq),
			Status:       rj.Status,
			Approved:     rj.Approved,
			Datetime:     ptime.New(*rj.Datetime).Format(config.JalaliDateTimeFormat),
			Memo:         rj.Memo,
			Voided:       rj.Voided,
			VoidedReason: rj.VoidReason,
			Type:         int32(rj.Type),
			CreatedAt:    ptime.New(*rj.CreatedAt).Format(config.JalaliDateTimeFormat),
		}
		jList.Journals = append(jList.Journals, &journal)
	}

	jList.CompanyName = request.CompanyName
	jList.AccountName = request.AccountName

	jList.FromCode = request.FromCode
	jList.ToCode = request.ToCode

	if request.FromDate != "" {
		date, err := time.Parse(config.DateTimeFormat, request.FromDate)
		if err == nil {
			jList.FromDate = ptime.New(date).Format(config.JalaliDateTimeFormat)
		} else {
			Log("error", err.Error())
		}
	}

	if request.FromDate != "" {
		date, err := time.Parse(config.DateTimeFormat, request.ToDate)

		if err == nil {
			jList.ToDate = ptime.New(date).Format(config.JalaliDateTimeFormat)
		} else {
			Log("error", err.Error())
		}
	}

	//if request.FromDate != "" {
	//	from, _ := time.Parse(config.DateTimeFormat, request.FromDate)
	//	jList.FromDate = ptime.New(from).Format(config.JalaliDateTimeFormat)
	//}
	//
	//if request.ToDate != "" {
	//	to, _ := time.Parse(config.DateTimeFormat, request.ToDate)
	//	jList.ToDate = ptime.New(to).Format(config.JalaliDateTimeFormat)
	//}

	stream, err := c.GetJournalListRender(context.Background(), &jList)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetJournalDetailsPdfReport(request *models.Journal, tenant *models.Tenant) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := journaldetails.NewJournalDetailserClient(conn)

	jDetais := journaldetails.JournalDetails{}

	journal := journaldetails.Journal{}

	jDetais.CompanyName = tenant.Name
	jDetais.Memo = request.Memo

	jDetais.LimitMessage = fmt.Sprintf("%s", ptime.New(time.Now()).Format(config.JalaliDateTimeFormat))
	jDetais.Currency = tenant.Setting.BusinessCurrency
	journal.Approved = request.Approved
	journal.Seq = int32(request.Seq)
	journal.Voided = request.Voided
	journal.VoidedReason = request.VoidReason
	journal.Memo = request.Memo
	journal.Status = request.Status
	journal.Type = int32(request.Type)
	journal.Id = int64(request.ID)
	journal.CreatedAt = ptime.New(*request.CreatedAt).Format(config.JalaliDateTimeFormat)
	//pt := ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)
	dt := ptime.New(*request.Datetime).Format(config.JalaliDateTimeFormat)

	journal.Datetime = dt

	jDetais.Journal = &journal
	for x := range request.Transactions {

		tr := &journaldetails.Transaction{
			Credit:   request.Transactions[x].Credit,
			Debit:    request.Transactions[x].Debit,
			DateTime: ptime.New(*request.Datetime).Format(config.JalaliDateTimeFormat),
			Memo:     fmt.Sprintf("%s", request.Transactions[x].Memo),
		}

		requestDefaultAccount := request.Transactions[x].DefaultAccount
		requestGeneralAccount := request.Transactions[x].GeneralAccount
		requestExtraAccount := request.Transactions[x].ExtraAccount

		tr.DefaultAccountName = requestDefaultAccount.Name
		tr.DefaultAccountCode = int64(requestDefaultAccount.Code)
		tr.DefaultAccountId = int64(requestDefaultAccount.ID)

		if requestGeneralAccount != nil {
			tr.GeneralAccountName = requestGeneralAccount.Name
			tr.GeneralAccountCode = int32(requestGeneralAccount.Code)
			tr.GeneralAccountId = int32(request.Transactions[x].GeneralAccountID)
		}

		if requestExtraAccount != nil {
			tr.ExtraAccountName = requestExtraAccount.Name
			tr.ExtraAccountCode = fmt.Sprintf("%d", requestExtraAccount.Code)
			tr.ExtraAccountId = int32(requestExtraAccount.ID)
		}

		jDetais.Transactions = append(jDetais.Transactions, tr)
	}

	stream, err := c.GetJournalDetailsRender(context.Background(), &jDetais)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetTurnoverPdfReport(request *dtos.GeneralJournalDto, tenant models.Tenant, account models.Account, extraAccount *models.ExtraAccount, from string, to string, fromCode int, toCode int) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := turnover.NewTurnovererClient(conn)

	tr := turnover.Turnover{}

	tr.LimitMessage = ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)
	tr.CompanyName = tenant.Name
	tr.CurrencyFormat = tenant.Setting.BusinessCurrency

	for x := range request.Rows {
		r := request.Rows[x]
		aCode, _ := ConvertStringToInt(r.GeneralAccountCode)
		gaCode, _ := ConvertStringToInt(r.GeneralAccountCode)
		exCode, _ := ConvertStringToInt(r.ExtraAccountCode)
		row := turnover.RowDTO{
			TransactionDate:    ptime.New(r.TransactionDate).Format(config.JalaliDateTimeFormat),
			JournalId:          int32(r.JournalId),
			AccountName:        r.AccountName,
			AccountCode:        int32(aCode),
			GeneralAccountName: r.GeneralAccountName,
			GeneralAccountCode: int32(gaCode),
			ExtraAccountName:   r.ExtraAccountName,
			ExtraAccountCode:   int32(exCode),
			Description:        r.Description,
			Debit:              r.Debit,
			Credit:             r.Credit,
			Reminder:           r.Reminder,
		}
		tr.Rows = append(tr.Rows, &row)
	}

	tr.BeforeTotalCredit = request.Before.Credit
	tr.BeforeTotalDebit = request.Before.Debit
	tr.BeforeTotalReminder = request.Before.Reminder

	fromDate, dateErr := time.Parse(config.DateTimeFormat, from)
	if dateErr == nil {
		tr.FromDate = ptime.New(fromDate).Format(config.JalaliDateTimeFormat)
	} else {
		Log("error", dateErr)
	}

	toDate, dateErr := time.Parse(config.DateTimeFormat, to)
	if dateErr == nil {
		tr.ToDate = ptime.New(toDate).Format(config.JalaliDateTimeFormat)
	} else {
		Log("error", dateErr)
	}

	if fromCode != 0 {
		tr.FromCode = fmt.Sprintf("%d", fromCode)
	}

	if toCode != 0 {
		tr.ToCode = fmt.Sprintf("%d", toCode)
	}

	tr.AccountName = fmt.Sprintf("%s", account.Name)

	if extraAccount != nil {
		tr.ExtraAccountName = fmt.Sprintf("%s", extraAccount.Name)
	}

	//meta:= turnover.ExtraAccountTypeMetaProps{Memo: }

	stream, err := c.GetTurnoverRender(context.Background(), &tr)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetGneralJournalPdfReport(request *dtos.GeneralJournalDto, tenant models.Tenant, account models.Account, from string, to string, fromCode int, toCode int) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := generalJournal.NewGeneralJournalerClient(conn)

	tr := generalJournal.GeneralJournal{}

	tr.LimitMessage = ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)
	tr.CompanyName = tenant.Name
	tr.CurrencyFormat = tenant.Setting.BusinessCurrency

	for x := range request.Rows {
		r := request.Rows[x]
		aCode, _ := ConvertStringToInt(r.GeneralAccountCode)
		gaCode, _ := ConvertStringToInt(r.GeneralAccountCode)
		exCode, _ := ConvertStringToInt(r.ExtraAccountCode)

		row := generalJournal.RowDTO{
			TransactionDate:    ptime.New(r.TransactionDate).Format(config.JalaliDateTimeFormat),
			JournalId:          int32(r.JournalId),
			AccountName:        r.AccountName,
			AccountCode:        int32(aCode),
			GeneralAccountName: r.GeneralAccountName,
			GeneralAccountCode: int32(gaCode),
			ExtraAccountName:   r.ExtraAccountName,
			ExtraAccountCode:   int32(exCode),
			Description:        r.Description,
			Debit:              r.Debit,
			Credit:             r.Credit,
			Reminder:           r.Reminder,
		}

		tr.Rows = append(tr.Rows, &row)

	}

	tr.BeforeTotalCredit = request.Before.Credit
	tr.BeforeTotalDebit = request.Before.Debit

	fromDate, fromDateErr := time.Parse(config.DateTimeFormat, from)
	if fromDateErr == nil {
		tr.FromDate = ptime.New(fromDate).Format(config.JalaliDateTimeFormat)
	} else {
		Log("error", fromDateErr)
	}

	toDate, toDateErr := time.Parse(config.DateTimeFormat, to)
	if toDateErr == nil {
		tr.ToDate = ptime.New(toDate).Format(config.JalaliDateTimeFormat)
	} else {
		Log("error", toDateErr)
	}

	if fromCode != 0 {
		tr.FromCode = fmt.Sprintf("%d", fromCode)
	}

	if toCode != 0 {
		tr.ToCode = fmt.Sprintf("%d", toCode)
	}

	tr.AccountName = fmt.Sprintf("%s", account.Name)

	//meta:= turnover.ExtraAccountTypeMetaProps{Memo: }

	stream, err := c.GetGeneralJournalRender(context.Background(), &tr)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetProfitAndLossPdfReport(request dtos.ProfitAndLossDTO, tenant models.Tenant, book *models.Book) ([]byte, error) {

	addr := PrintServerAddr
	printServerAddrEnv := os.Getenv("PRINT_SERVER_ADDR")
	if printServerAddrEnv != "" {
		addr = printServerAddrEnv
	}

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := profitAndLoss.NewProfitAndLosserClient(conn)

	body := profitAndLoss.ProfitAndLossDTO{
		CompanyName:      tenant.Name,
		BusinessCurrency: tenant.Setting.BusinessCurrency,
		DateTime:         ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat),
		TotalTax:         request.TaxTotal,
		ResultBeforeTax:  request.ResultBeforeTax,
		ResultAfterTax:   request.ResultAfterTax,
	}

	for _, income := range request.Incomes {
		incomeAccount := profitAndLoss.ProfitAndLossAccountDTO{
			AccountName: income.AccountName,
			Balance:     income.Balance,
		}
		body.Incomes = append(body.Incomes, &incomeAccount)
	}

	for _, expense := range request.Expenses {
		expsenseAccount := profitAndLoss.ProfitAndLossAccountDTO{
			AccountName: expense.AccountName,
			Balance:     expense.Balance,
		}
		body.Expenses = append(body.Expenses, &expsenseAccount)
	}

	if book != nil {
		body.LimitMessage = fmt.Sprintf("%s %s", ptime.New(book.EndDate).Format(config.JalaliDateTimeFormat), "برای دوره مالی منتهی به")
	}

	body.DateTime = ptime.Now(ptime.Iran()).Format(config.JalaliDateTimeFormat)

	stream, err := c.GetProfitAndLossRender(context.Background(), &body)

	if err != nil {
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err
}
