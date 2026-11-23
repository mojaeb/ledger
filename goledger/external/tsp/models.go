package tsp

import "time"

type Payment struct {
	Iinn string `json:"iinn" default:"0"`
	Acn  string `json:"acn" default:"0"`
	Trmn string `json:"trmn" default:"0"`
	Trn  string `json:"trn" default:"0"`
	Pcn  string `json:"pcn" default:"0"`
	Pid  string `json:"pid" default:"0"`
	Pdt  string `json:"pdt" default:"0"`
}

type Body struct {
	Sstid   string `json:"sstid" default:"0"`
	Sstt    string `json:"sstt" default:"0"`
	Mu      string `json:"mu" default:"0"`
	Am      string `json:"am" default:"0"`
	Fee     string `json:"fee" default:"0"`
	Cfee    string `json:"cfee" default:"0"`
	Cut     string `json:"cut" default:"0"`
	Exr     string `json:"exr" default:"0"`
	Prdis   string `json:"prdis" default:"0"`
	Dis     string `json:"dis" default:"0"`
	Adis    string `json:"adis" default:"0"`
	Vra     string `json:"vra" default:"0"`
	Vam     string `json:"vam" default:"0"`
	Odt     string `json:"odt" default:"0"`
	Odr     string `json:"odr" default:"0"`
	Odam    string `json:"odam" default:"0"`
	Olt     string `json:"olt" default:"0"`
	Olr     string `json:"olr" default:"0"`
	Olam    string `json:"olam" default:"0"`
	Consfee string `json:"consfee" default:"0"`
	Spro    string `json:"spro" default:"0"`
	Bros    string `json:"bros" default:"0"`
	Tcpbs   string `json:"tcpbs" default:"0"`
	Cop     string `json:"cop" default:"0"`
	Vop     string `json:"vop" default:"0"`
	Bsrn    string `json:"bsrn" default:"0"`
	Tsstam  string `json:"tsstam" default:"0"`
}

type Extension struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Header struct {
	Taxid    string  `json:"taxid" default:"0"`
	Indatim  string  `json:"indatim" default:"0"`
	Indati2m string  `json:"indati2m" default:"0"`
	Inty     string  `json:"inty" default:"0"`
	Inno     string  `json:"inno" default:"0"`
	Irtaxid  *string `json:"irtaxid" default:"0"`
	Inp      string  `json:"inp" default:"0"`
	Ins      string  `json:"ins" default:"0"`
	Tins     string  `json:"tins" default:"0"`
	Tob      string  `json:"tob" default:"0"`
	Bid      string  `json:"bid" default:"0"`
	Tinb     string  `json:"tinb" default:"0"`
	Sbc      string  `json:"sbc" default:"0"`
	Bpc      string  `json:"bpc" default:"0"`
	Bbc      string  `json:"bbc" default:"0"`
	Ft       string  `json:"ft" default:"0"`
	Bpn      string  `json:"bpn" default:"0"`
	Scln     string  `json:"scln" default:"0"`
	Scc      string  `json:"scc" default:"0"`
	Crn      string  `json:"crn" default:"0"`
	Billid   string  `json:"billid" default:"0"`
	Tprdis   string  `json:"tprdis" default:"0"`
	Tdis     string  `json:"tdis" default:"0"`
	Tadis    string  `json:"tadis" default:"0"`
	Tvam     string  `json:"tvam" default:"0"`
	Todam    string  `json:"todam" default:"0"`
	Tbill    string  `json:"tbill" default:"0"`
	Setm     string  `json:"setm" default:"0"`
	Cap      string  `json:"cap" default:"0"`
	Insp     string  `json:"insp" default:"0"`
	Tvop     string  `json:"tvop" default:"0"`
	Dpvb     string  `json:"dpvb" default:"0"`
	Tax17    string  `json:"tax17" default:"0"`
}

type TspRequest struct {
	Serial    uint64      `json:"-"`
	Date      *time.Time  `json:"-"`
	Header    *Header     `json:"header"`
	Body      []Body      `json:"body"`
	Extension []Extension `json:"extension"`
	Payments  []Payment   `json:"payments"`
}

type TspResponse struct {
	Status  bool                   `json:"status"`
	Message string                 `json:"message"`
	Code    int                    `json:"code"`
	Data    map[string]interface{} `json:"data"`
}

func (t *Header) SetDefalut() {

	t.Taxid = "0"
	t.Indatim = "0"
	t.Indati2m = "0"
	t.Inty = "0"
	t.Inno = "0"
	t.Irtaxid = nil
	t.Inp = "0"
	t.Ins = "0"
	t.Tins = "0"
	t.Tob = "0"
	t.Bid = "0"
	t.Tinb = "0"
	t.Sbc = "0"
	t.Bpc = "0"
	t.Bbc = "0"
	t.Ft = "0"
	t.Bpn = "0"
	t.Scln = "0"
	t.Scc = "0"
	t.Crn = "0"
	t.Billid = "0"
	t.Tprdis = "0"
	t.Tdis = "0"
	t.Tadis = "0"
	t.Tvam = "0"
	t.Todam = "0"
	t.Tbill = "0"
	t.Setm = "0"
	t.Cap = "0"
	t.Insp = "0"
	t.Tvop = "0"
	t.Dpvb = "0"
	t.Tax17 = "0"
}

func (t *Body) SetDefalut() {

	t.Sstid = "0"
	t.Sstt = "0"
	t.Mu = "0"
	t.Am = "0"
	t.Fee = "0"
	t.Cfee = "0"
	t.Cut = "0"
	t.Exr = "0"
	t.Prdis = "0"
	t.Dis = "0"
	t.Adis = "0"
	t.Vra = "0"
	t.Vam = "0"
	t.Odt = "0"
	t.Odr = "0"
	t.Odam = "0"
	t.Olt = "0"
	t.Olr = "0"
	t.Olam = "0"
	t.Consfee = "0"
	t.Spro = "0"
	t.Bros = "0"
	t.Tcpbs = "0"
	t.Cop = "0"
	t.Vop = "0"
	t.Bsrn = "0"
	t.Tsstam = "0"
}

func (t *Payment) SetDefalut() {

	t.Iinn = "0"
	t.Acn = "0"
	t.Trmn = "0"
	t.Trn = "0"
	t.Pcn = "0"
	t.Pid = "0"
	t.Pdt = "0"

}
