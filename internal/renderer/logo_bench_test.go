package renderer

import (
	"context"
	"testing"

	"danfse-service/internal/domain/models"
	"danfse-service/internal/service"
)

func BenchmarkRenderer_Renderizar(b *testing.B) {
	renderer, err := NewRenderer()
	if err != nil {
		b.Fatal(err)
	}

	nota := models.NFSe{}
	nota.InfNFSe.Id = "NFS123456"
	nota.InfNFSe.NNFSe = "1"
	nota.InfNFSe.AmbGer = "1"
	nota.InfNFSe.Emit.EnderNac.XMun = "São Paulo"
	nota.InfNFSe.Emit.EnderNac.UF = "SP"
	nota.InfNFSe.DPS.InfDPS.TpAmb = 1
	nota.InfNFSe.DPS.InfDPS.TpEmit = 1
	nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ = "Serviço de teste"
	nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF = "SP"
	nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.Pais = "Brasil"
	nota.InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ = 100
	nota.InfNFSe.Valores.VLiq = 100
	nota.ExibicaoDescServ = "Serviço de teste"
	nota.ExibicaoCompl = "Informações complementares"
	nota.ExibicaoLinhaTributos = "Totais aproximados dos Tributos: -"

	doc := service.NovoServicoApresentacaoDanfse().Apresentar(nota)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pdf, err := renderer.Renderizar(context.Background(), doc)
		if err != nil {
			b.Fatal(err)
		}
		if len(pdf) == 0 {
			b.Fatal("PDF vazio")
		}
	}
}
