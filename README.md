# PDF Merger (Združevalnik PDF)

Enostaven program v jeziku Go za združevanje več PDF datotek v eno s preprostim vlečenjem in spuščanjem (Drag & Drop).

## Ključne lastnosti
- **Enostavna uporaba**: Izberite PDF datoteke in jih povlecite na `.exe` datoteko.
- **Pametno poimenovanje**: Rezultat se shrani v isto mapo kot prva datoteka, z imenom prve datoteke in časovnim žigom (npr. `Dokument - 2026-03-16_08-00-00.pdf`).
- **Samodejno zapiranje**: Program se po uspešnem delu samodejno zapre, ob napaki pa počaka na uporabnika.
- **Slovenski jezik**: Celoten uporabniški vmesnik je v slovenščini.

## Navodila za uporabo
1. V raziskovalcu (Windows Explorer) izberite dve ali več PDF datotek.
   - *Nasvet*: Vrstni red združevanja je odvisen od vrstnega reda izbire. Prvo kliknite tisto datoteko, ki naj bo prva v združenem dokumentu.
2. Izbrane datoteke povlecite in spustite na datoteko `pdf-merger.exe`.
3. Program bo združil datoteke in ustvaril nov PDF v isti mapi.

## Namestitev (za razvijalce)
Če želite program zgraditi sami, potrebujete nameščen [Go](https://go.dev/).

```bash
# Kloniranje repozitorija
git clone https://github.com/vasi-uporabnik/pdf-merger.git
cd pdf-merger

# Namestitev odvisnosti
go mod tidy

# Gradnja programa
go build -o pdf-merger.exe
```

## Odvisnosti
Program uporablja knjižnico [pdfcpu](https://github.com/pdfcpu/pdfcpu) za procesiranje PDF dokumentov.
