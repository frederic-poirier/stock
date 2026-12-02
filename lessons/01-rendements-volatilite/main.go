/*
Leçon 1 — Barres OHLCV, rendements et volatilité

Cette leçon pose trois outils pour la suite : la barre de prix, le
rendement, la volatilité. Pas de promesse de gain. On apprend à mesurer
un mouvement avant d'en raconter un.


1. La barre, et pourquoi le prix nu ne suffit pas

Une barre OHLCV tient dans cinq nombres. Elle résume un intervalle —
ici, une séance :

    Open     ouverture
    High     plus haut
    Low      plus bas
    Close    clôture
    Volume   titres échangés

Deux prix ne se comparent pas tels quels. De 100 $ à 102 $, le mouvement
est de 2 %, et ce 2 % a le même sens pour un titre à 100 $ que pour un
titre beaucoup plus cher. Ce qu'on compare, c'est le changement.

Rendement simple :

    R_t = P_t / P_{t-1} - 1

De 100 $ à 102 $ :

    R_t = 102 / 100 - 1 = 0,02

Rendement logarithmique :

    r_t = ln(P_t / P_{t-1})

Sur un petit mouvement, r_t ~ R_t. L'écart devient visible quand le cours
bouge fort. L'intérêt des logs est ailleurs : ils s'additionnent dans le
temps. Le rendement logarithmique d'une semaine est la somme des rendements
logarithmiques journaliers. Ce n'est pas vrai des rendements simples.

Un aller-retour de prix le montre. 100 $ monte à 110 $, puis revient
à 100 $ :

    simple : +10 %, puis 100/110 - 1 = -9,09 %. La somme n'est pas nulle.
    log    : ln(110/100) + ln(100/110) = 0

Le prix est revenu au départ. La somme des logs le dit. La somme des
rendements simples ne le dit pas.

La volatilité est l'écart-type de ces rendements logarithmiques
journaliers. On la ramène à l'échelle d'une année en multipliant par la
racine du nombre de séances, environ 252 :

    sigma_annuel = sigma_quotidien * sqrt(252)

Un titre à 20 % de volatilité annuelle s'écarte davantage de son cours
qu'un titre à 10 %. Ce nombre est une échelle de dispersion. Il ne dit
pas où sera le cours demain.


2. Le croisement de moyennes mobiles

Stratégie classique. On calcule deux moyennes du cours de clôture, l'une
sur 20 séances, l'autre sur 50.

    croix d'or (golden cross)
        la moyenne courte passe au-dessus de la longue : on achète
    croix de la mort (death cross)
        la moyenne courte passe en dessous : on vend, ou on vend à découvert

Pourquoi cela peut marcher. Les tendances existent, certaines années, sur
certains titres. La moyenne mobile lisse le bruit d'une séance à l'autre
et ne garde que le mouvement qui dure assez pour déplacer la moyenne.

Pourquoi cela rate souvent.

    Retard. La moyenne suit le prix, elle ne le précède pas. Le signal
    d'achat arrive après une partie de la hausse, le signal de vente
    après une partie de la baisse.

    Marché sans tendance. C'est le régime le plus fréquent. Les deux
    moyennes se croisent sans cesse : des whipsaws, des allers-retours
    qui n'ont rien d'une tendance. Chaque croisement est une perte.

    Frais et fourchette. La commission et l'écart entre le cours acheteur
    et le cours vendeur (bid-ask) retirent un peu à chaque ordre. Une
    stratégie tout juste positive sur le papier devient négative une fois
    ces coûts comptés.

    Surapprentissage. 20 et 50 ne sont pas une loi. Si on les a retenus
    parce qu'ils gagnent sur AAPL entre 2017 et 2021, on a ajusté les
    fenêtres à un passé précis. Rien ne dit qu'ils gagneront ensuite.


----------------------------------------------------------------------
ÉNONCÉ DE L'EXERCICE
----------------------------------------------------------------------

Télécharger environ un an de barres quotidiennes d'AAPL. Calculer les
rendements simples et les rendements logarithmiques. Afficher, pour
chaque série, la moyenne et l'écart-type (diviseur n-1). Afficher la
volatilité annualisée à partir des rendements logarithmiques.

Source gratuite, sans clé : Market History
https://getmarkethistory.com/docs/guides/download-historical-price-data/

L'échantillon gratuit couvre environ les deux dernières années. La forme
de la requête :

https://getmarkethistory.com/api/v1/bars/stocks/us/AAPL/1d?start=YYYY-MM-DD&end=YYYY-MM-DD&format=csv

Le programme demande la dernière année révolue, jusqu'à hier UTC. Une
année glissante reste dans ces deux ans. Une fenêtre fixe, par exemple
2025-01-01 → 2025-12-31, en sort vers janvier 2027 et la requête échoue.

Environ une requête datée toutes les 30 secondes, par adresse. Les
horodatages sont en UTC. Le CSV commence par une ligne d'en-tête :
symbol, timestamp, symbol_id, open, high, low, close, vwap, volume,
puis d'autres colonnes.

Bonus. Moyenne mobile simple à 20 jours sur le Close. Compter les jours
où elle est au-dessus de la moyenne mobile simple à 50 jours. On observe
seulement : pas de backtest pour l'instant.

Question à ruminer. Si une action monte de 10 % puis baisse de 10 %,
êtes-vous revenu au point de départ ? Qu'est-ce qui change si vous
additionnez les rendements logarithmiques plutôt que les rendements
simples ?
*/

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Bar est une barre OHLCV : prix et volume sur un intervalle.
type Bar struct {
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume float64
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "erreur: %v\n", err)
		os.Exit(1)
	}
}

// aaplDailyURL demande un an de barres quotidiennes AAPL, jusqu'à hier
// UTC. L'échantillon gratuit couvre environ deux ans : une année
// glissante y reste, une fenêtre fixe finit par en sortir.
func aaplDailyURL(now time.Time) string {
	end := now.UTC().AddDate(0, 0, -1)
	start := end.AddDate(-1, 0, 0)
	return fmt.Sprintf(
		"https://getmarkethistory.com/api/v1/bars/stocks/us/AAPL/1d?start=%s&end=%s&format=csv",
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)
}

func run() error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(aaplDailyURL(time.Now()))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("statut HTTP %s", resp.Status)
	}

	bars, err := parseBars(resp.Body)
	if err != nil {
		return err
	}
	if len(bars) == 0 {
		fmt.Println("0 barres")
		return nil
	}

	// Les pages arrivent de la plus ancienne à la plus récente.
	fmt.Printf("%d barres, du %s au %s\n",
		len(bars),
		bars[0].Time.UTC().Format("2006-01-02"),
		bars[len(bars)-1].Time.UTC().Format("2006-01-02"),
	)

	// TODO(exercice) — le squelette s'arrête ici.
	// À partir des Close, dans l'ordre chronologique :
	//   rendements simples          R_t = P_t / P_{t-1} - 1
	//   rendements logarithmiques   r_t = ln(P_t / P_{t-1})
	// Afficher la moyenne et l'écart-type (diviseur n-1) de chaque série,
	// puis la volatilité annualisée :
	//   sigma_annuel = sigma_quotidien * sqrt(252)
	// où sigma_quotidien est l'écart-type des r_t.
	//
	// Bonus : moyenne mobile simple à 20 jours du Close, et nombre de jours
	// où elle est au-dessus de la moyenne mobile simple à 50 jours.
	// Observation seulement, pas de backtest.
	return nil
}

// parseBars lit un CSV Market History. La première ligne est l'en-tête ;
// les colonnes sont repérées par leur nom.
func parseBars(r io.Reader) ([]Bar, error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("en-tête CSV: %w", err)
	}

	col := make(map[string]int, len(header))
	for i, name := range header {
		col[strings.TrimSpace(name)] = i
	}
	for _, name := range []string{"timestamp", "open", "high", "low", "close", "volume"} {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("colonne manquante: %s", name)
		}
	}

	var bars []Bar
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			return bars, nil
		}
		if err != nil {
			return nil, err
		}
		bar, err := parseBar(rec, col)
		if err != nil {
			return nil, err
		}
		bars = append(bars, bar)
	}
}

func parseBar(rec []string, col map[string]int) (Bar, error) {
	rawTime, err := cell(rec, col, "timestamp")
	if err != nil {
		return Bar{}, err
	}
	t, err := time.Parse(time.RFC3339, rawTime)
	if err != nil {
		return Bar{}, fmt.Errorf("timestamp %q: %w", rawTime, err)
	}

	open, err := num(rec, col, "open")
	if err != nil {
		return Bar{}, err
	}
	high, err := num(rec, col, "high")
	if err != nil {
		return Bar{}, err
	}
	low, err := num(rec, col, "low")
	if err != nil {
		return Bar{}, err
	}
	closePx, err := num(rec, col, "close")
	if err != nil {
		return Bar{}, err
	}
	vol, err := num(rec, col, "volume")
	if err != nil {
		return Bar{}, err
	}

	return Bar{
		Time:   t,
		Open:   open,
		High:   high,
		Low:    low,
		Close:  closePx,
		Volume: vol,
	}, nil
}

func cell(rec []string, col map[string]int, name string) (string, error) {
	i, ok := col[name]
	if !ok {
		return "", fmt.Errorf("colonne manquante: %s", name)
	}
	if i >= len(rec) {
		return "", fmt.Errorf("colonne %s absente de la ligne", name)
	}
	return strings.TrimSpace(rec[i]), nil
}

func num(rec []string, col map[string]int, name string) (float64, error) {
	raw, err := cell(rec, col, name)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s %q: %w", name, raw, err)
	}
	return v, nil
}
