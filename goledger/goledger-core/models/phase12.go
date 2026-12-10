package models

import "time"

// Payroll run statuses
const (
	PayrollDraft  = "draft"  // calculated, can be recalculated
	PayrollLocked = "locked" // journal posted; payslips can no longer change
	PayrollPaid   = "paid"   // net salaries paid
)

// Employee is a person on the payroll. ExtraAccountId (optional) links the person account whose payable
// balance tracks what the company owes him.
type Employee struct {
	Model
	Code            string     `json:"code" gorm:"type:varchar(30);not null;uniqueIndex:ux_employee_code"`
	FirstName       string     `json:"first_name" gorm:"type:varchar(100)"`
	LastName        string     `json:"last_name" gorm:"type:varchar(100);not null"`
	NationalId      string     `json:"national_id" gorm:"type:varchar(20)"`
	InsuranceNumber string     `json:"insurance_number" gorm:"type:varchar(30)"`
	ExtraAccountId  uint64     `json:"extra_account_id,omitempty"`
	HireDate        *time.Time `json:"hire_date"`
	TerminationDate *time.Time `json:"termination_date,omitempty"`
	Children        int        `json:"children"`
	Status          string     `json:"status" gorm:"type:varchar(15);default:active;index"` // active | terminated
	BookId          uint64     `json:"book_id" gorm:"index;uniqueIndex:ux_employee_code"`
}

// EmploymentContract is a pay decree (حکم کارگزینی): the monthly base salary valid in a date range.
type EmploymentContract struct {
	Model
	EmployeeId uint64     `json:"employee_id" gorm:"not null;index"`
	Title      string     `json:"title" gorm:"type:varchar(150)"`
	BaseSalary float64    `json:"base_salary"`
	ValidFrom  *time.Time `json:"valid_from"`
	ValidTo    *time.Time `json:"valid_to,omitempty"`
	BookId     uint64     `json:"book_id" gorm:"index"`
}

// PayrollParam is a yearly parameter (rates, ceilings, ...). Nothing legal is built into the code.
type PayrollParam struct {
	Model
	Year   int     `json:"year" gorm:"not null;uniqueIndex:ux_payroll_param"`
	Key    string  `json:"key" gorm:"type:varchar(60);not null;uniqueIndex:ux_payroll_param"`
	Value  float64 `json:"value"`
	BookId uint64  `json:"book_id" gorm:"index;uniqueIndex:ux_payroll_param"`
}

// TaxBracket is one step of the monthly progressive tax table of a year (To = 0: no upper limit).
type TaxBracket struct {
	Model
	Year        int     `json:"year" gorm:"not null;index"`
	FromAmount  float64 `json:"from_amount"`
	ToAmount    float64 `json:"to_amount"`
	RatePercent float64 `json:"rate_percent"`
	BookId      uint64  `json:"book_id" gorm:"index"`
}

// PayItem is a configurable benefit or deduction with a formula (see the payroll formula language).
type PayItem struct {
	Model
	Code      string `json:"code" gorm:"type:varchar(40);not null;uniqueIndex:ux_pay_item_code"`
	Title     string `json:"title" gorm:"type:varchar(150);not null"`
	Kind      string `json:"kind" gorm:"type:varchar(12);not null"` // benefit | deduction
	Formula   string `json:"formula" gorm:"type:varchar(500);not null"`
	Taxable   bool   `json:"taxable"`
	Insurable bool   `json:"insurable"`
	IsActive  bool   `json:"is_active" gorm:"default:true"`
	SortOrder int    `json:"sort_order"`
	BookId    uint64 `json:"book_id" gorm:"index;uniqueIndex:ux_pay_item_code"`
}

// AttendanceRecord is the status of one employee on one day: present, absent, leave_paid, leave_unpaid,
// mission or holiday (leaves, missions and absences are statuses, not separate tables).
type AttendanceRecord struct {
	Model
	EmployeeId    uint64    `json:"employee_id" gorm:"not null;uniqueIndex:ux_attendance_day"`
	Date          time.Time `json:"date" gorm:"not null;uniqueIndex:ux_attendance_day"`
	Status        string    `json:"status" gorm:"type:varchar(15);not null"`
	OvertimeHours float64   `json:"overtime_hours"`
	Note          string    `json:"note"`
	BookId        uint64    `json:"book_id" gorm:"index"`
}

// BonusPenalty is a one-off addition (bonus) or deduction (penalty) of a month.
type BonusPenalty struct {
	Model
	EmployeeId uint64  `json:"employee_id" gorm:"not null;index"`
	Year       int     `json:"year" gorm:"index"`
	Month      int     `json:"month" gorm:"index"`
	Kind       string  `json:"kind" gorm:"type:varchar(10)"` // bonus | penalty
	Title      string  `json:"title" gorm:"type:varchar(200)"`
	Amount     float64 `json:"amount"`
	Taxable    bool    `json:"taxable"`
	Insurable  bool    `json:"insurable"`
	BookId     uint64  `json:"book_id" gorm:"index"`
}

// PayrollRun is the payroll of one Jalali month. A locked run can no longer change.
type PayrollRun struct {
	Model
	Year             int        `json:"year" gorm:"not null;uniqueIndex:ux_payroll_run"`
	Month            int        `json:"month" gorm:"not null;uniqueIndex:ux_payroll_run"`
	Status           string     `json:"status" gorm:"type:varchar(10);default:draft;index"`
	TotalGross       float64    `json:"total_gross"`
	TotalNet         float64    `json:"total_net"`
	TotalInsurance   float64    `json:"total_insurance"` // employee + employer share
	TotalTax         float64    `json:"total_tax"`
	JournalId        uint64     `json:"journal_id,omitempty"`
	PaymentJournalId uint64     `json:"payment_journal_id,omitempty"`
	PaidAt           *time.Time `json:"paid_at,omitempty"`
	Payslips         []*Payslip `json:"payslips,omitempty" gorm:"foreignKey:RunId"`
	BookId           uint64     `json:"book_id" gorm:"index;uniqueIndex:ux_payroll_run"`
	Version          int        `json:"version" gorm:"default:1"`
}

// Payslip is the computed pay of one employee in a run.
type Payslip struct {
	Model
	RunId             uint64         `json:"run_id" gorm:"not null;index"`
	EmployeeId        uint64         `json:"employee_id" gorm:"not null;index"`
	Employee          *Employee      `json:"employee,omitempty" gorm:"foreignKey:EmployeeId"`
	WorkedDays        float64        `json:"worked_days"`
	OvertimeHours     float64        `json:"overtime_hours"`
	Gross             float64        `json:"gross"`
	InsuranceBase     float64        `json:"insurance_base"`
	EmployeeInsurance float64        `json:"employee_insurance"`
	EmployerInsurance float64        `json:"employer_insurance"`
	TaxableIncome     float64        `json:"taxable_income"`
	Tax               float64        `json:"tax"`
	OtherDeductions   float64        `json:"other_deductions"`
	Net               float64        `json:"net"`
	Lines             []*PayslipLine `json:"lines,omitempty" gorm:"foreignKey:PayslipId"`
	BookId            uint64         `json:"book_id" gorm:"index"`
}

// PayslipLine is one line of a payslip (earned base, overtime, benefits, bonuses, deductions, insurance, tax).
type PayslipLine struct {
	Model
	PayslipId uint64  `json:"payslip_id" gorm:"not null;index"`
	Code      string  `json:"code" gorm:"type:varchar(40)"`
	Title     string  `json:"title" gorm:"type:varchar(200)"`
	Kind      string  `json:"kind" gorm:"type:varchar(15)"`
	Amount    float64 `json:"amount"`
}
