// Package pdf renders PDF documents (donation receipts now; reports in a later phase).
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/shopspring/decimal"
	"github.com/skip2/go-qrcode"
	"github.com/trust-ngo/backend/internal/utils"
)

// ReceiptData is everything printed on a donation receipt (FR-4.6).
type ReceiptData struct {
	ReceiptNo     string
	DonorName     string
	NGOName       string
	CampaignTitle string
	Amount        decimal.Decimal
	PaidAt        time.Time
	PaymentID     string
	Status        string // success | refunded
	VerifyURL     string // encoded into the QR code
}

// Receipt renders the PDF receipt. Fonts are the PDF core fonts (Latin text), so the rupee
// sign is written as "INR". Text outside Latin-1 is replaced by "?". Compression is off so the
// text stays readable in tests and by simple tools.
func Receipt(d ReceiptData) ([]byte, error) {
	p := fpdf.New("P", "mm", "A4", "")
	p.SetCompression(false)
	p.SetTitle("Donation receipt "+d.ReceiptNo, false)
	p.SetAuthor("Trust-NGO", false)
	tr := p.UnicodeTranslatorFromDescriptor("")
	clean := func(s string) string { return tr(s) }
	p.SetMargins(20, 20, 20)
	p.AddPage()

	// brand bar (primary-600)
	p.SetFillColor(15, 118, 110)
	p.Rect(0, 0, 210, 24, "F")
	p.SetTextColor(255, 255, 255)
	p.SetFont("Helvetica", "B", 18)
	p.SetXY(20, 8)
	p.CellFormat(100, 8, "Trust-NGO", "", 0, "L", false, 0, "")
	p.SetFont("Helvetica", "", 10)
	p.SetXY(120, 9)
	p.CellFormat(70, 6, "Donation receipt", "", 0, "R", false, 0, "")

	p.SetTextColor(15, 23, 42)
	p.SetXY(20, 36)
	p.SetFont("Helvetica", "B", 16)
	p.CellFormat(0, 8, "Thank you for your donation", "", 1, "L", false, 0, "")
	p.SetFont("Helvetica", "", 10)
	p.SetTextColor(100, 116, 139)
	p.CellFormat(0, 6, "Every rupee, traced.", "", 1, "L", false, 0, "")
	p.Ln(6)

	row := func(label, value string) {
		p.SetFont("Helvetica", "", 10)
		p.SetTextColor(100, 116, 139)
		p.CellFormat(45, 8, label, "", 0, "L", false, 0, "")
		p.SetFont("Helvetica", "B", 11)
		p.SetTextColor(15, 23, 42)
		p.MultiCell(0, 8, clean(value), "", "L", false)
	}
	row("Receipt no.", d.ReceiptNo)
	row("Donor", d.DonorName)
	row("Campaign", d.CampaignTitle)
	row("NGO", d.NGOName)
	row("Amount", "INR "+utils.IndianGrouping(d.Amount))
	row("Date", d.PaidAt.In(time.FixedZone("IST", 5*3600+1800)).Format("02 Jan 2006, 15:04 IST"))
	row("Payment id", d.PaymentID)
	status := "Paid"
	if d.Status == "refunded" {
		status = "Refunded"
	}
	row("Status", status)

	if d.VerifyURL != "" {
		pngBytes, err := qrRGBPNG(d.VerifyURL, 256)
		if err != nil {
			return nil, fmt.Errorf("receipt qr: %w", err)
		}
		opt := fpdf.ImageOptions{ImageType: "PNG"}
		p.RegisterImageOptionsReader("qr", opt, bytes.NewReader(pngBytes))
		y := p.GetY() + 8
		p.ImageOptions("qr", 20, y, 32, 32, false, opt, 0, "")
		p.SetXY(56, y+4)
		p.SetFont("Helvetica", "", 9)
		p.SetTextColor(100, 116, 139)
		p.MultiCell(110, 5, "Scan to follow how this donation is used: allocation, milestones, expenses and evidence.\n"+d.VerifyURL, "", "L", false)
	}

	p.SetY(-30)
	p.SetFont("Helvetica", "", 8)
	p.SetTextColor(100, 116, 139)
	p.MultiCell(0, 4, "This receipt confirms a donation made through Trust-NGO. It was generated automatically and is valid without a signature.", "", "L", false)

	if p.Err() {
		return nil, fmt.Errorf("receipt pdf: %w", p.Error())
	}
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, fmt.Errorf("receipt pdf: %w", err)
	}
	return buf.Bytes(), nil
}

// qrRGBPNG renders a QR code as an opaque 8-bit RGB PNG (rather than go-qrcode's default 1-bit
// paletted PNG) so strict desktop PDF viewers open the embedded XObject cleanly.
func qrRGBPNG(content string, size int) ([]byte, error) {
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	src := qr.Image(size)
	rgb := image.NewRGBA(src.Bounds())
	draw.Draw(rgb, rgb.Bounds(), src, src.Bounds().Min, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, rgb); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
