<h1 align="center">💡 İzmir Open Data · Kullanım Örnekleri</h1>

<p align="center">
  <i>Bu klasör, <code>izmir-open-data-go</code> paketinin gerçek projelerde nasıl etkin bir şekilde kullanılacağını gösteren referans uygulamaları içerir.</i>
</p>

---

## 🎯 Amacımız

SDK'yı (Yazılım Geliştirme Kiti) kendi projelerinize entegre ederken ihtiyacınız olabilecek **en yaygın** veri çekme senaryolarını çalışır (canlı) kodlar üzerinden göstermek ve mimari standardı yansıtmaktır.

## 📂 Örnekler Listesi

| Örnek Adı | İlgili Dosya | Açıklama |
| :--- | :--- | :--- |
| 🏥 **Temel Kullanım** | [`temel_kullanim/main.go`](temel_kullanim/main.go) | Hastaneler, Muhtarlıklar ve Nöbetçi Eczaneler üzerinden temel API çağırma, liste parse etme ve hata yönetimi stratejilerini gösterir. |

*(Proje genişledikçe buraya Ulaşım, Çevre ve Kültürel Etkinlikler gibi farklı senaryolara ait pratik örnekler eklenecektir.)*

## 🚀 Nasıl Çalıştırılır?

Örnek kodların kurulu olduğu klasöre terminal (komut satırı) üzerinden girerek doğrudan Go'nun `run` komutu ile test edebilirsiniz. Herhangi bir derleme (build) işlemine gerek yoktur:

```bash
# İstediğiniz bir örnek klasörüne girin
cd temel_kullanim

# Örneği canlı verilerle çalıştırın
go run main.go
```

### 📋 Örnek Terminal Çıktısı:
```text
--- Hastaneler ---
Toplam 86 hastane bulundu.
İlk Hastane: Buca Seyfi Demirsoy Devlet Hastanesi

--- Nöbetçi Eczaneler ---
Toplam 71 nöbetçi eczane bulundu.
Örnek Nöbetçi Eczane: Merkez Eczanesi - Konak

--- Muhtarlıklar ---
Toplam 1296 muhtarlık bulundu.
İlk Muhtarlık: Akdeniz Mahallesi Muhtarlığı
```

> **Geliştirici Notu:** Örnek `main.go` dosyalarındaki kodları inceleyerek `context.Context` (bağlam/timeout) kullanımını ve Go'nun dil standardı olan modern hata yönetimi (`error handling`) altyapısının SDK üzerinde nasıl kurgulandığını inceleyebilirsiniz.
