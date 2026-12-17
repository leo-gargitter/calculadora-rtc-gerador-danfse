package models

import "encoding/xml"

type NFSe struct {
	Versao                string `xml:"versao,attr"`
	MarcaDagua            string
	ExibicaoDescServ      string
	ExibicaoCompl         string
	ExibicaoLinhaTributos string
	VExclusoesReducoesBC  float64
	TextoDescServOriginal string
	TextoComplOriginal    string
	XMLName               xml.Name `xml:"NFSe"`
	InfNFSe               InfNFSe  `xml:"infNFSe"`
}

type InfNFSe struct {
	Id             string   `xml:"Id,attr"`
	Situacao       string   `xml:"situacao,attr"`
	Qrcode         string   `xml:"qrcode,attr"`
	DhProc         string   `xml:"dhProc"`
	NNFSe          string   `xml:"nNFSe"`
	NDFSe          string   `xml:"nDFSe"`
	AmbGer         string   `xml:"ambGer"`
	CStat          string   `xml:"cStat"`
	XLocEmi        string   `xml:"xLocEmi"`
	CLocIncid      string   `xml:"cLocIncid"`
	XLocIncid      string   `xml:"xLocIncid"`
	XUFIncid       string   `xml:"xUFIncid"`
	XPaisIncid     string   `xml:"xPaisIncid"`
	XTribNac       string   `xml:"xTribNac"`
	XTribMun       string   `xml:"xTribMun"`
	XOutInf        string   `xml:"xOutInf"`
	XNBS           string   `xml:"xNBS"`
	XLocPrestacao  string   `xml:"xLocPrestacao"`
	CPaisPrestacao string   `xml:"cPaisPrestacao"`
	DPS            DPS      `xml:"DPS"`
	Emit           Emitente `xml:"emit"`
	Valores        Valores  `xml:"valores"`
	IBSCBS         *IBSCBS  `xml:"IBSCBS"`
}

type DPS struct {
	InfDPS InfDPS `xml:"infDPS"`
}

type InfDPS struct {
	Id      string        `xml:"Id,attr"`
	NDPS    string        `xml:"nDPS"`
	Serie   string        `xml:"serie"`
	DhEmi   string        `xml:"dhEmi"`
	DCompet string        `xml:"dCompet"`
	CLocEmi string        `xml:"cLocEmi"`
	XUFEmi  string        `xml:"xUFEmi"`
	TpEmit  int           `xml:"tpEmit"`
	TpAmb   int           `xml:"tpAmb"`
	FinNFSe *int          `xml:"finNFSe"`
	IndDest *int          `xml:"indDest"`
	Prest   *Prestador    `xml:"prest"`
	Toma    *Tomador      `xml:"toma"`
	Dest    *Destinatario `xml:"dest"`
	Interm  *Interm       `xml:"interm"`
	Serv    Servico       `xml:"serv"`
	Valores ValoresDPS    `xml:"valores"`
	Subst   Subst         `xml:"subst"`
	IBSCBS  *IBSCBSDPS    `xml:"IBSCBS"`
}

// --- EMITENTE ---
type Emitente struct {
	CNPJ     string   `xml:"CNPJ"`
	CPF      string   `xml:"CPF"`
	NIF      string   `xml:"NIF"`
	CNaoNIF  int      `xml:"cNaoNIF"`
	IM       string   `xml:"IM"`
	XNome    string   `xml:"xNome"`
	XFant    string   `xml:"xFant"`
	Fone     string   `xml:"fone"`
	Email    string   `xml:"email"`
	EnderNac Endereco `xml:"enderNac"`
	EnderExt *EndExt  `xml:"enderExt"`
}

// --- TOMADOR ---
type Tomador struct {
	CNPJ    string           `xml:"CNPJ"`
	CPF     string           `xml:"CPF"`
	NIF     string           `xml:"NIF"`
	CNaoNIF int              `xml:"cNaoNIF"`
	IM      string           `xml:"IM"`
	XNome   string           `xml:"xNome"`
	Fone    string           `xml:"fone"`
	Email   string           `xml:"email"`
	End     *EnderecoTomador `xml:"end"`
}

type EnderecoTomador struct {
	XLgr    string  `xml:"xLgr"`
	Nro     string  `xml:"nro"`
	XCpl    string  `xml:"xCpl"`
	XBairro string  `xml:"xBairro"`
	EndNac  *EndNac `xml:"endNac"`
	EndExt  *EndExt `xml:"endExt"`
}

type EndNac struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XCpl    string `xml:"xCpl"`
	XBairro string `xml:"xBairro"`
	CMun    string `xml:"cMun"`
	XMun    string `xml:"xMun"`
	UF      string `xml:"UF"`
	CEP     string `xml:"CEP"`
}

// --- INTERMEDIARIO ---
type Interm struct {
	CNPJ    string      `xml:"CNPJ"`
	CPF     string      `xml:"CPF"`
	NIF     string      `xml:"NIF"`
	CNaoNIF int         `xml:"cNaoNIF"`
	IM      string      `xml:"IM"`
	XNome   string      `xml:"xNome"`
	Fone    string      `xml:"fone"`
	Email   string      `xml:"email"`
	End     EnderecoDPS `xml:"end"`
}

// --- DESTINATÁRIO ---
type Destinatario struct {
	CNPJ  string           `xml:"CNPJ"`
	CPF   string           `xml:"CPF"`
	NIF   string           `xml:"NIF"`
	XNome string           `xml:"xNome"`
	Fone  string           `xml:"fone"`
	Email string           `xml:"email"`
	End   *EnderecoTomador `xml:"end"`
}

// --- ENDEREÇOS ---
type Endereco struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XCpl    string `xml:"xCpl"`
	XBairro string `xml:"xBairro"`
	XMun    string `xml:"xMun"`
	CMun    string `xml:"cMun"`
	UF      string `xml:"UF"`
	CEP     string `xml:"CEP"`
}

type EnderecoDPS struct {
	XLgr    string    `xml:"xLgr"`
	Nro     string    `xml:"nro"`
	XCpl    string    `xml:"xCpl"`
	XBairro string    `xml:"xBairro"`
	EndNac  *Endereco `xml:"endNac"`
	EndExt  *EndExt   `xml:"endExt"`
}

type EndExt struct {
	XCidade  string `xml:"xCidade"`
	CPais    string `xml:"cPais"`
	CEndPost string `xml:"cEndPost"`
}

// --- SERVICO ---
type Prestador struct {
	CNPJ    string       `xml:"CNPJ"`
	CPF     string       `xml:"CPF"`
	NIF     string       `xml:"NIF"`
	CNaoNIF int          `xml:"cNaoNIF"`
	IM      string       `xml:"IM"`
	XNome   string       `xml:"xNome"`
	Fone    string       `xml:"fone"`
	Email   string       `xml:"email"`
	End     *EnderecoDPS `xml:"end"`
	RegTrib RegTrib      `xml:"regTrib"`
}

type RegTrib struct {
	OpSimpNac     int    `xml:"opSimpNac"`
	RegApTribSN   int    `xml:"regApTribSN"`
	RegApIBSCBSSN string `xml:"regApIBSCBSSN"`
	RegEspTrib    int    `xml:"regEspTrib"`
}

type Servico struct {
	CServ     CServ     `xml:"cServ"`
	Obra      Obra      `xml:"obra"`
	InfoCompl InfoCompl `xml:"infoCompl"`
	LocPrest  LocPrest  `xml:"locPrest"`
	AtvEvento AtvEvento `xml:"atvEvento"`
}

type LocPrest struct {
	CLocPrestacao  string `xml:"cLocPrestacao"`
	CPaisPrestacao string `xml:"cPaisPrestacao"`
	UF             string `xml:"UF"`
	Pais           string `xml:"pais"`
}

type CServ struct {
	CTribNac  string `xml:"cTribNac"`
	CTribMun  string `xml:"cTribMun"`
	XDescServ string `xml:"xDescServ"`
	CNBS      string `xml:"cNBS"`
	XTribNac  string `xml:"xTribNac"`
	CAtvSN    string `xml:"cAtvSN"`
}

type Obra struct {
	CObra        string `xml:"cObra"`
	InscImobFisc string `xml:"inscImobFisc"`
}

type InfoCompl struct {
	XInfComp string    `xml:"xInfComp"`
	IdDocTec string    `xml:"idDocTec"`
	DocRef   string    `xml:"docRef"`
	XPed     string    `xml:"xPed"`
	XOutInf  string    `xml:"xOutInf"`
	GItemPed []ItemPed `xml:"gItemPed"`
}

type ItemPed struct {
	XItemPed string `xml:"xItemPed"`
}

type AtvEvento struct {
	IdAtvEvt string `xml:"idAtvEvt"`
}

type Subst struct {
	ChSubstda string `xml:"chSubstda"`
}

type Valores struct {
	VLiq               float64  `xml:"vLiq"`
	VBC                float64  `xml:"vBC"`
	VISSQN             float64  `xml:"vISSQN"`
	PAliqAplic         *float64 `xml:"pAliqAplic"`
	VCalcBM            float64  `xml:"vCalcBM"`
	TpBM               int      `xml:"tpBM"`
	VCalcDR            float64  `xml:"vCalcDR"`
	VCalcAjusteBCISSQN float64  `xml:"vCalcAjusteBCISSQN"`
	VTotalRet          float64  `xml:"vTotalRet"`
}

type ValoresDPS struct {
	VServPrest      VServPrest      `xml:"vServPrest"`
	VDescCondIncond VDescCondIncond `xml:"vDescCondIncond"`
	VDedRed         VDedRed         `xml:"vDedRed"`
	VAjusteBC       VAjusteBC       `xml:"vAjusteBC"`
	Trib            Trib            `xml:"trib"`
}

type VServPrest struct {
	VServ float64 `xml:"vServ"`
}

type VDescCondIncond struct {
	VDescCond   float64 `xml:"vDescCond"`
	VDescIncond float64 `xml:"vDescIncond"`
}

type VDedRed struct {
	PDR float64 `xml:"pDR"`
	VDR float64 `xml:"vDR"`
}

type VAjusteBC struct {
	PAjusteBCISSQN *float64           `xml:"pAjusteBCISSQN"`
	VAjusteBCISSQN float64            `xml:"vAjusteBCISSQN"`
	Documentos     DocumentosAjusteBC `xml:"documentos"`
}

type DocumentosAjusteBC struct {
	DocAjusteBC []DocAjusteBC `xml:"docAjusteBC"`
}

type DocAjusteBC struct {
	TpAjusteBC   string         `xml:"tpAjusteBC"`
	VTotDoc      float64        `xml:"vTotDoc"`
	VAjusteAplic float64        `xml:"vAjusteAplic"`
	DtEmiDoc     string         `xml:"dtEmiDoc"`
	DocOutro     DocOutroAjuste `xml:"docOutro"`
	Fornec       FornecedorDoc  `xml:"fornec"`
}

type DocOutroAjuste struct {
	NDoc string `xml:"nDoc"`
	XDoc string `xml:"xDoc"`
}

type FornecedorDoc struct {
	CNPJ  string `xml:"CNPJ"`
	XNome string `xml:"xNome"`
}

type Trib struct {
	TribMun *TribMun `xml:"tribMun"`
	TribFed *TribFed `xml:"tribFed"`
	TotTrib TotTrib  `xml:"totTrib"`
}

type TribMun struct {
	TribISSQN   int      `xml:"tribISSQN"`
	TpRetISSQN  int      `xml:"tpRetISSQN"`
	CPaisResult string   `xml:"cPaisResult"`
	TpImunidade int      `xml:"tpImunidade"`
	ExigSusp    ExigSusp `xml:"exigSusp"`
	BM          BM       `xml:"BM"`
}

type ExigSusp struct {
	TpSusp    int    `xml:"tpSusp"`
	NProcesso string `xml:"nProcesso"`
}

type BM struct {
	NBM      string  `xml:"nBM"`
	VRedBCBM float64 `xml:"vRedBCBM"`
}

type TribFed struct {
	VRetIRRF  float64    `xml:"vRetIRRF"`
	VRetCSLL  float64    `xml:"vRetCSLL"`
	VRetCP    float64    `xml:"vRetCP"`
	PisCofins *PisCofins `xml:"piscofins"`
}

type PisCofins struct {
	CST            string  `xml:"CST"`
	VBCPisCofins   float64 `xml:"vBCPisCofins"`
	PAliqPis       float64 `xml:"pAliqPis"`
	PAliqCofins    float64 `xml:"pAliqCofins"`
	VCofins        float64 `xml:"vCofins"`
	VPis           float64 `xml:"vPis"`
	TpRetPisCofins int     `xml:"tpRetPisCofins"`
}

type TotTrib struct {
	VTotTrib    VTotTrib `xml:"vTotTrib"`
	PTotTrib    PTotTrib `xml:"pTotTrib"`
	PTotTribSN  *float64 `xml:"pTotTribSN"`
	IndTotTrib  *int     `xml:"indTotTrib"`
	temVTotTrib bool
	temPTotTrib bool
}

func (t *TotTrib) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var aux struct {
		VTotTrib   *VTotTrib `xml:"vTotTrib"`
		PTotTrib   *PTotTrib `xml:"pTotTrib"`
		PTotTribSN *float64  `xml:"pTotTribSN"`
		IndTotTrib *int      `xml:"indTotTrib"`
	}
	if err := d.DecodeElement(&aux, &start); err != nil {
		return err
	}
	if aux.VTotTrib != nil {
		t.VTotTrib = *aux.VTotTrib
		t.temVTotTrib = true
	}
	if aux.PTotTrib != nil {
		t.PTotTrib = *aux.PTotTrib
		t.temPTotTrib = true
	}
	t.PTotTribSN = aux.PTotTribSN
	t.IndTotTrib = aux.IndTotTrib
	return nil
}

func (t TotTrib) TemVTotTrib() bool { return t.temVTotTrib }
func (t TotTrib) TemPTotTrib() bool { return t.temPTotTrib }

type VTotTrib struct {
	VTotTribFed float64 `xml:"vTotTribFed"`
	VTotTribEst float64 `xml:"vTotTribEst"`
	VTotTribMun float64 `xml:"vTotTribMun"`
}

type PTotTrib struct {
	PTotTribFed float64 `xml:"pTotTribFed"`
	PTotTribEst float64 `xml:"pTotTribEst"`
	PTotTribMun float64 `xml:"pTotTribMun"`
}

type IBSCBSDPS struct {
	FinNFSe     *int          `xml:"finNFSe"`
	CIndOp      string        `xml:"cIndOp"`
	Imoveis     []Imovel      `xml:"imovel"`
	BensMoveis  *BensMoveis   `xml:"bensMoveis"`
	Condominios []Condominio  `xml:"condominios"`
	Dest        *Destinatario `xml:"dest"`
	Valores     ValoresIBSCBS `xml:"valores"`
}

type IBSCBS struct {
	XLocalidadeIncid string            `xml:"xLocalidadeIncid"`
	UF               string            `xml:"uf"`
	CLocalidadeIncid string            `xml:"cLocalidadeIncid"`
	Valores          ValoresIBSCBSResp `xml:"valores"`
	TotCIBS          TotCIBS           `xml:"totCIBS"`
}

type ValoresIBSCBS struct {
	Trib TribIBSCBS `xml:"trib"`
}

type TribIBSCBS struct {
	CST        string  `xml:"CST"`
	CClassTrib string  `xml:"cClassTrib"`
	GIBSCBS    GIBSCBS `xml:"gIBSCBS"`
}

type GIBSCBS struct {
	CST        string `xml:"CST"`
	CClassTrib string `xml:"cClassTrib"`
}

type ValoresIBSCBSResp struct {
	VBC                     float64    `xml:"vBC"`
	VCalcReeRepRes          float64    `xml:"vCalcReeRepRes"`
	VCalcAjusteBCIBSCBS     float64    `xml:"vCalcAjusteBCIBSCBS"`
	VCalcAjusteBCLocImoveis float64    `xml:"vCalcAjusteBCLocImoveis"`
	VReceitaBrutaSN         float64    `xml:"vReceitaBrutaSN"`
	PIBSSN                  float64    `xml:"pIBSSN"`
	VIBSSN                  float64    `xml:"vIBSSN"`
	PCBSSN                  float64    `xml:"pCBSSN"`
	VCBSSN                  float64    `xml:"vCBSSN"`
	UF                      AliqIBSUF  `xml:"uf"`
	Mun                     AliqIBSMun `xml:"mun"`
	Fed                     AliqCBS    `xml:"fed"`
}

type AliqIBSUF struct {
	PIBSUF      *float64 `xml:"pIBSUF"`
	PAliqEfetUF *float64 `xml:"pAliqEfetUF"`
	PRedAliqUF  *float64 `xml:"pRedAliqUF"`
}

type AliqIBSMun struct {
	PIBSMun      *float64 `xml:"pIBSMun"`
	PAliqEfetMun *float64 `xml:"pAliqEfetMun"`
	PRedAliqMun  *float64 `xml:"pRedAliqMun"`
}

type AliqCBS struct {
	PCBS         *float64 `xml:"pCBS"`
	PAliqEfetCBS *float64 `xml:"pAliqEfetCBS"`
	PRedAliqCBS  *float64 `xml:"pRedAliqCBS"`
}

type TotCIBS struct {
	GIBS    GIBSTot `xml:"gIBS"`
	GCBS    GCBSTot `xml:"gCBS"`
	GTribSN GTribSN `xml:"gTribSN"`
	VTotNF  float64 `xml:"vTotNF"`
}

type GTribSN struct {
	PIBSSN float64 `xml:"pIBSSN"`
	VIBSSN float64 `xml:"vIBSSN"`
	PCBSSN float64 `xml:"pCBSSN"`
	VCBSSN float64 `xml:"vCBSSN"`
}

type GIBSTot struct {
	VIBSTot    float64    `xml:"vIBSTot"`
	GIBSMunTot GIBSMunTot `xml:"gIBSMunTot"`
	GIBSUFTot  GIBSUFTot  `xml:"gIBSUFTot"`
}

type GIBSMunTot struct {
	VIBSMun *float64 `xml:"vIBSMun"`
}

type GIBSUFTot struct {
	VIBSUF *float64 `xml:"vIBSUF"`
}

type GCBSTot struct {
	VCBS float64 `xml:"vCBS"`
}

type Imovel struct {
	CMun         string               `xml:"cMun"`
	XMun         string               `xml:"xMun"`
	UF           string               `xml:"UF"`
	InscImobFisc string               `xml:"inscImobFisc"`
	GLocacao     GLocacao             `xml:"gLocacao"`
	GUnidImob    []UnidadeImobiliaria `xml:"gUnidImob"`
}

type GLocacao struct {
	DVencOrig      string  `xml:"dVencOrig"`
	PCopropr       float64 `xml:"pCopropr"`
	VTotOper       float64 `xml:"vTotOper"`
	VDescIncondTot float64 `xml:"vDescIncondTot"`
	VDescCondTot   float64 `xml:"vDescCondTot"`
}

type UnidadeImobiliaria struct {
	CCIB         string         `xml:"cCIB"`
	InscImobFisc string         `xml:"inscImobFisc"`
	End          EnderecoImovel `xml:"end"`
}

type EnderecoImovel struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XCpl    string `xml:"xCpl"`
	XBairro string `xml:"xBairro"`
	CEP     string `xml:"CEP"`
}

type BensMoveis struct {
	BemMovel []BemMovel `xml:"bemMovel"`
}

type BemMovel struct {
	CNCMBemMovel   string `xml:"cNCMBemMovel"`
	XNCMBemMovel   string `xml:"xNCMBemMovel"`
	QtdNCMBemMovel string `xml:"qtdNCMBemMovel"`
}

type Condominio struct {
	DVencOrig string               `xml:"dVencOrig"`
	GCobranca []CobrancaCondominio `xml:"gCobranca"`
	GDesconto []DescontoCondominio `xml:"gDesconto"`
}

type CobrancaCondominio struct {
	TpCobranca  string  `xml:"tpCobranca"`
	XTpCobranca string  `xml:"xTpCobranca"`
	VCobranca   float64 `xml:"vCobranca"`
}

type DescontoCondominio struct {
	TpDesconto  string  `xml:"tpDesconto"`
	XTpDesconto string  `xml:"xTpDesconto"`
	VDesconto   float64 `xml:"vDesconto"`
}
