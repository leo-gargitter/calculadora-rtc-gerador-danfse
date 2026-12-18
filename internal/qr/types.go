// Copyright 2026 Carlos Munoz and the Folio Authors
// SPDX-License-Identifier: Apache-2.0

package qr

// Barcode é uma matriz de módulos de QR Code pronta para rasterização.
type Barcode struct {
	modules [][]bool
	width   int
	height  int
}

func (b *Barcode) Width() int        { return b.width }
func (b *Barcode) Height() int       { return b.height }
func (b *Barcode) Modules() [][]bool { return b.modules }
