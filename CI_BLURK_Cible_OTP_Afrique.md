# Cible OTP — Afrique (Priorité Burkina Faso)

## Objectif
Identifier des **institutions et entreprises** susceptibles d’avoir besoin d’une **API OTP** (envoi + vérification) pour sécuriser leurs parcours : **KYC/onboarding, authentification, récupération de compte, validation de transactions, activation de numéro**.

> Document de **base de prospection**. À enrichir au fur et à mesure (contacts, liens, statut des démarches, offres).

---

## 1) Burkina Faso — Top cibles

### A) FinTech / Mobile Money / PSP / Banques
**Besoins OTP typiques**
- KYC : validation numéro, vérification identité (souvent SMS)
- Auth/MFA : connexion + OTP
- Récupération de compte : reset accès
- Antifraude : actions sensibles (changement infos, validation transaction)

**Rôles à viser**
- CTO / Head of Engineering
- Product Owner / Responsable Produit
- Sécurité / Fraud
- IT / Intégration Systèmes
- Compliance / KYC

### B) Microfinance / IMF
**Besoins OTP typiques**
- Ouverture de compte et validation numéro
- Confirmation d’opérations sensibles
- Alertes & notifications sécurisées

### C) Télécom / écosystèmes SIM (B2B)
**Besoins OTP typiques**
- Activation/validation numéros pour partenaires
- Intégration “OTP provider” pour services tiers

### D) Services publics / e-gov / e-services
**Besoins OTP typiques**
- Création/validation compte citoyen (téléphone)
- Accès sécurisé aux e-services
- Récupération identifiants
- Vérification lors d’inscriptions (éducation, santé, démarches)

### E) Plateformes digitales (e-commerce, recrutement, billetterie)
**Besoins OTP typiques**
- Vérification utilisateur (anti-fraude)
- Accès compte + récupération
- Sécurisation des paiements/confirmations

---

## 2) Afrique (autres pays) — opportunités similaires

### Pays souvent très demandeurs d’OTP (Afrique francophone)
- Côte d’Ivoire
- Sénégal
- Cameroun
- Togo
- Bénin
- Niger
- Mali

**Besoins** : KYC, authentification, antifraude (souvent via SMS).

---

## 3) Ce que votre API résout (à présenter aux prospects)
- OTP **usage unique** (réduction fraude)
- **TTL configurable** (ex: 300s)
- API claire :
  - `POST /v1/otp/send`
  - `POST /v1/otp/verify`
  - `GET /health`
- Intégration simple (Docker + variables d’environnement)

---

## 4) Pack d’infos à fournir lors du contact
- Documentation API + schémas request/response
- Exemples curl/Postman
- SLA & latence attendue
- Stratégie sécurité (JWT, rate-limit via API gateway si besoin)
- Plan déploiement (dev/staging/prod)

---

## 5) Liste de suivi (à compléter)

### Leads (Burkina Faso)
- [ ] FinTech / Mobile Money — Contact : 
- [ ] Banque / PSP — Contact : 
- [ ] Microfinance / IMF — Contact : 
- [ ] Télécom / agrégateur — Contact : 
- [ ] Administration / e-gov — Contact : 

### Statut
- Contacté
- Réunion planifiée
- PoC en cours
- Go / No‑Go
- Refus (raison)

---

## 6) Dossier IA / Consultation
À utiliser (ou créer) :
- `docs/CibleOTP_NotesPourIA/`

---

## Annexe technique (résumé)
- Stockage OTP : Redis
- Config : `.env` (port, RedisURL, Twilio credentials, TTL, JWT secret)


