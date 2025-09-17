# Penjelasan Context di Go
Context di gunakan untuk di tempelkan di goroutines, ketika context di parrent melakukan cancel
maka context child nya akan berhenti melakukan proses

## 1. Context itu Immutable
- `context.Context` **tidak bisa diubah** (immutable).
- Kalau kita "menambahkan" nilai atau cancel/deadline, sebenarnya kita **membuat context baru** dari context lama.
- Jadi, context lama tetap utuh.

---

## 2. Hierarki Context
Context bekerja seperti **pohon (tree)**:  
- Ada **parent** dan **child**.  
- Child dibuat dari parent dengan fungsi seperti:
  - `context.WithCancel`
  - `context.WithDeadline`
  - `context.WithTimeout`
  - `context.WithValue`

Contoh pohon context:

```
A (parent)
├── B
│   ├── D
│   └── E
└── C
    ├── F
    └── G
```

---

## 3. Propagasi Cancel
- **Jika `B` dibatalkan (`cancel B`)** → maka `D` dan `E` ikut batal.  
- Tapi **A, C, F, dan G** tidak terpengaruh.  

- **Jika `A` dibatalkan (`cancel A`)** → semua turunannya (`B, C, D, E, F, G`) ikut batal.  

⚡ Cancel **hanya mempengaruhi subtree** (anak dan cucu) dari context yang dibatalkan,  
bukan parent atau sibling.

---

## 4. Kesimpulan
- Context **immutable** → selalu membuat turunan baru, bukan mengubah yang lama.  
- Cancel **turun ke bawah**, tidak naik ke atas.  
- Parent cancel → semua child kena.  
- Child cancel → hanya subtree child itu yang kena.