/*
Leçon 1 — Barres OHLCV, rendements et volatilité

On part de zéro. Pas besoin de connaître les statistiques : chaque
notion est un calcul qu'on fait d'abord à la main, sur quelques
nombres inventés. Le programme, ensuite, refait le même calcul sur
un an de vraies séances d'Apple (AAPL). On apprend à mesurer un
mouvement. On ne cherche pas un gain.


1. Une journée de bourse, en cinq nombres

Chaque jour, le marché produit une barre. On dit aussi un chandelier :
le dessin a un corps et des mèches. Ici, une barre, c'est seulement
cinq nombres, pour une séance.

    Open     ouverture, le premier prix de la journée
    High     le plus haut prix touché
    Low      le plus bas prix touché
    Close    clôture, le dernier prix de la journée
    Volume   combien d'actions ont changé de mains

Exemple inventé, le titre ABC, lundi :

    Open      100
    High      105
    Low        98
    Close     102
    Volume    1000000

La séance a commencé à 100, est montée jusqu'à 105, est descendue
jusqu'à 98, et s'est terminée à 102. Un million d'actions ont été
échangées. Sur un chandelier, le corps irait de 100 à 102, la mèche
haute jusqu'à 105, la mèche basse jusqu'à 98.

On utilise surtout le Close. L'ouverture n'est qu'un prix, au début.
Le plus haut et le plus bas peuvent n'avoir duré qu'un instant. La
clôture est le prix sur lequel la journée s'est arrêtée, une fois que
ceux qui voulaient acheter ou vendre ont eu le temps de le faire. Les
rendements et les moyennes, plus bas, se calculent sur le Close.

Le niveau du prix ne dit pas si l'entreprise est grosse. Ce qui mesure
la taille, c'est la capitalisation : le prix multiplié par le nombre
d'actions.

    capitalisation = prix * nombre d'actions

Dix actions à 100 $, ou vingt actions à 50 $, c'est la même
capitalisation : 1000 $. Un fractionnement (un split) fait cela. Lors
d'un split 2 pour 1, chaque action est remplacée par deux, et le prix
est divisé par deux. L'entreprise ne vaut ni plus ni moins. Le cours a
été coupé, rien de plus.

Les prix ajustés réécrivent l'historique pour que cette coupure ne
ressemble pas à un krach. Avant le split le cours était 200 $. Après,
il cote 100 $, et l'ancien 200 $ est affiché comme 100 $ dans la série
ajustée. La courbe reste continue. Pour un rendement qui traverse un
split, on prend des prix ajustés. Sans ajustement, le split a l'air
d'une chute de 50 % qui n'a pas eu lieu.


2. Pourquoi un pourcentage, et pas des dollars

Un titre passe de 100 $ à 102 $. Gain : 2 $.
Un autre passe de 2000 $ à 2040 $. Gain : 40 $.

Le second gain a l'air plus gros. Les deux ont bougé de 2 %. Le
pourcentage est le même mouvement, comparable d'un titre à l'autre.
Ce pourcentage s'appelle le rendement.


3. Le rendement simple, pas à pas

P_t est le Close d'aujourd'hui. P_{t-1} est celui d'hier.

    R_t = P_t / P_{t-1} - 1

Hier 100, aujourd'hui 102 :

    102 / 100 = 1,02
    1,02 - 1  = 0,02

0,02, c'est 2 %. On garde souvent 0,02 dans les calculs, et on le lit
« 2 % » à la fin.

Une baisse, de 100 à 97 :

    97 / 100 - 1 = -0,03

soit -3 %. Le signe moins veut dire que le cours a baissé.


4. Le logarithme, sans prérequis

ln se lit « logarithme naturel ». Il répond à une question : quelle
puissance de e donne ce nombre ?

e est un nombre fixe, environ 2,718. Il apparaît dès qu'une croissance
se compose sans arrêt. Pour cette leçon, retenir « environ 2,718 »
suffit.

    ln(x) = la puissance y telle que e^y = x

Puisque e^0 = 1, on a ln(1) = 0. Quelques valeurs, à connaître de vue :

    ln(1)    =  0
    ln(1,10) ~  0,0953
    ln(0,90) ~ -0,1054
    ln(2)    ~  0,693
    ln(0,5)  ~ -0,693

La propriété qui sert tout le temps : un produit devient une somme.

    ln(a*b) = ln(a) + ln(b)

Vérification avec la table. 2 * 0,5 = 1, et

    ln(2) + ln(0,5) ~ 0,693 + (-0,693) = 0 = ln(1)

Les rendements d'une semaine se multiplient : lundi, puis mardi, puis
mercredi. Le log transforme cette chaîne de multiplications en une
addition.


5. Le rendement logarithmique

    r_t = ln(P_t / P_{t-1})

De 100 à 102 :

    102 / 100 = 1,02
    r_t = ln(1,02) ~ 0,0198

Le rendement simple du même jour était 0,02. Proche, pas identique.
Six différences, toutes utiles.

5.1. Enchaîner deux jours, c'est multiplier.

+10 %, puis -10 %, ne revient pas au départ.

    départ 100
    +10 %  -> 100 * 1,10 = 110
    -10 %  -> 110 * 0,90 = 99

On termine à 99, soit 1 % sous le départ. Le produit des facteurs le
dit aussi : 1,10 * 0,90 = 0,99.

Les logs du même chemin :

    ln(1,10) + ln(0,90) ~ 0,0953 + (-0,1054) = -0,0101

Environ -1 %, pas zéro. Additionner les rendements simples donne
0,10 + (-0,10) = 0, ce qui est faux : on n'est pas revenu à 100.
Additionner les logs donne environ -0,010, ce qui colle à 99.

5.2. Les logs s'additionnent dans le temps.

Le rendement log d'une semaine est la somme des rendements log des
jours. Le rapport de prix de la semaine est le produit des rapports
de chaque jour, et ln transforme ce produit en somme.

Un aller-retour de prix, 100 puis 110 puis de nouveau 100 :

    simple : +0,10, puis 100/110 - 1 = -0,0909
             la somme vaut +0,0091, pas zéro
    log    : ln(1,10) + ln(100/110) = 0

Le prix est revenu. La somme des logs le dit. La somme des rendements
simples ne le dit pas.

5.3. Doubler, et couper en deux.

Rendement simple :

    prix * 2 : 2/1 - 1 = +1,00     soit +100 %
    prix / 2 : 0,5/1 - 1 = -0,50   soit -50 %

+100 % et -50 % n'ont pas la même taille. Pourtant doubler et être
coupé en deux sont le même geste, dans les deux sens.

Rendement log :

    ln(2)   ~ +0,693
    ln(0,5) ~ -0,693

Même taille, signes opposés.

5.4. Le rendement simple a un plancher, pas de plafond.

Le prix ne descend pas sous zéro. De 100 à 0 :

    R = 0/100 - 1 = -1     soit -100 %

Sur une position achetée, on ne perd pas plus que la mise : le
rendement simple ne descend pas sous -1. Vers le haut, rien n'arrête.
+200 % et +1000 % sont possibles. Il y a un plancher d'un côté, pas
de plafond de l'autre.

Le log n'a pas ce plancher à -1. Quand le prix se rapproche de 0,
ln(prix / ancien prix) part vers les grands nombres négatifs.

5.5. Un portefeuille se mélange en rendements simples.

La moitié de l'argent est sur A, qui gagne 10 %. L'autre moitié est
sur B, qui gagne 0 %. Le portefeuille a gagné :

    0,5 * 0,10 + 0,5 * 0,00 = 0,05     soit 5 %

C'est une moyenne pondérée des rendements simples. Les logs ne se
mélangent pas ainsi : la moyenne pondérée des logs n'est pas le log
du portefeuille. On calcule d'abord le rendement simple, avec les
poids. Si on veut le log du portefeuille, on prend ensuite

    ln(1 + rendement simple du portefeuille)

5.6. Sur un petit mouvement, les deux sont presque égaux.

    ln(1+R) ~ R

    R       ln(1+R)
    0,01    0,00995
    0,05    0,0488
    0,20    0,1823
    0,50    0,4055

À 1 %, l'écart est minuscule. À 50 %, ln(1,50) vaut 0,405 et non
0,50 : on ne peut plus les confondre. Une séance ordinaire : les deux
réponses se ressemblent. Un grand mouvement : non.


6. La moyenne

La moyenne est le centre d'une liste. On additionne, on divise par le
nombre de valeurs.

Cinq rendements journaliers, écrits en pour cent pour calculer à la
main : 1, 2, 3, 4 et 5.

    somme = 1 + 2 + 3 + 4 + 5 = 15
    moyenne = 15 / 5 = 3

Le centre de cette liste est +3 %. Dans le programme on fera le même
calcul sur des nombres comme 0,01 plutôt que 1. C'est la même chose,
écrit en proportion et non en points de pourcentage.


7. L'écart-type

L'écart-type dit de combien un jour s'écarte, en général, de la
moyenne. C'est une distance typique au centre, pas le pire jour.

On reprend 1, 2, 3, 4, 5. La moyenne est 3.

Écart de chaque jour à la moyenne :

    1 - 3 = -2
    2 - 3 = -1
    3 - 3 =  0
    4 - 3 = +1
    5 - 3 = +2

On met ces écarts au carré. Sans le carré, les négatifs annuleraient
les positifs, et la dispersion vaudrait zéro alors que les jours ne
sont pas tous égaux :

    (-2)^2 = 4
    (-1)^2 = 1
     0^2   = 0
    (+1)^2 = 1
    (+2)^2 = 4

Somme des carrés = 4 + 1 + 0 + 1 + 4 = 10.

On divise par n-1. Ici n = 5, donc on divise par 4 :

    10 / 4 = 2,5

On divise par n-1, et non par n, parce qu'on a déjà utilisé la liste
pour calculer la moyenne : avec peu de jours, diviser par n donnerait
une dispersion un peu trop petite.

La racine carrée ramène les carrés à l'échelle des écarts de départ :

    sqrt(2,5) ~ 1,58

L'écart-type vaut environ 1,58 point de pourcentage. La moyenne est
3 %. Un jour ordinaire de cette liste s'en écarte d'environ 1,6 point,
pas de 10.


8. La volatilité, et l'année

La volatilité, ici, est l'écart-type des rendements logarithmiques
journaliers. Si cet écart-type vaut 0,02, un jour ordinaire s'écarte
d'environ 2 % de la moyenne des logs. C'est une échelle, pour comparer
deux titres. Ce n'est pas une prévision du cours de demain.

On l'exprime souvent par an. Une année de bourse compte environ 252
séances, pas 365 : la bourse est fermée le week-end et les jours
fériés.

Si les jours ne s'imitent pas (on dit qu'ils sont indépendants), les
variances s'additionnent. La variance est le nombre d'avant la racine :
la somme des carrés, divisée par n-1. L'écart-type en est la racine.

Exemple. Écart-type quotidien = 0,01.

    variance d'un jour = 0,01 * 0,01 = 0,0001
    variance de 252 jours = 252 * 0,0001 = 0,0252
    écart-type de l'année = sqrt(0,0252) ~ 0,159

Le même calcul, en une ligne :

    sigma_annuel = sigma_quotidien * sqrt(252)
                 = 0,01 * sqrt(252)
                 ~ 0,01 * 15,87
                 ~ 0,159

Environ 16 %, pas 252 %. L'écart-type grandit comme la racine du
nombre de jours, parce que c'est la variance qui s'ajoute, et la
racine défait le carré. sqrt(252) vaut environ 15,87.


9. La moyenne mobile, à la main

Une moyenne mobile à 3 jours est la moyenne des 3 dernières clôtures.
On la recalcule chaque jour : la fenêtre avance d'un cran.

Clôtures : 10, 11, 12, 11, 13

    jour 3 : (10 + 11 + 12) / 3 = 11
    jour 4 : (11 + 12 + 11) / 3 = 11,33
    jour 5 : (12 + 11 + 13) / 3 = 12

Les jours 1 et 2 n'ont pas encore 3 clôtures : pas de moyenne.

La stratégie classique compare deux fenêtres du Close, 20 jours et
50 jours.

    croix d'or : la moyenne de 20 passe au-dessus de celle de 50.
        On achète.
    croix de la mort : la moyenne de 20 passe en dessous.
        On vend, ou on vend à découvert.

Pourquoi cela peut marcher. Certaines périodes ont une tendance. La
moyenne ignore une séance isolée. Elle ne bouge que si le cours pousse
assez longtemps.

Pourquoi cela rate souvent.

    La moyenne est en retard. Elle tourne après le prix. On achète une
    hausse déjà commencée, on la vend après une partie de la baisse.

    Le cas le plus courant est un marché sans tendance. Les deux
    moyennes se croisent sans arrêt : des whipsaws, des allers-retours.
    Chaque croisement coûte.

    Les frais, et l'écart entre le prix acheteur et le prix vendeur
    (le bid-ask), retirent un peu à chaque ordre.

    20 et 50 ne sont pas une loi. Si on les a choisis parce qu'ils
    gagnaient sur AAPL de 2017 à 2021, on a ajusté les fenêtres à ce
    passé-là. Rien ne dit que les mêmes nombres gagneront après.


----------------------------------------------------------------------
ÉNONCÉ DE L'EXERCICE
----------------------------------------------------------------------

Les fonctions à remplir sont en bas du fichier. Chacune a un TODO.
Tant qu'un TODO est vide, la ligne correspondante affiche 0. Ce 0
n'est pas le résultat du marché.

Go écrit les nombres avec un point : 0.02, pas 0,02. C'est la même
valeur. 0.02 dans l'affichage, c'est le 0,02 du cours.

Les données : environ un an de barres quotidiennes AAPL, sans clé,
chez Market History.

https://getmarkethistory.com/docs/guides/download-historical-price-data/

La forme de l'adresse :

https://getmarkethistory.com/api/v1/bars/stocks/us/AAPL/1d?start=YYYY-MM-DD&end=YYYY-MM-DD&format=csv

L'échantillon gratuit couvre environ deux ans. Le programme demande
la dernière année, jusqu'à hier UTC, pour rester dans cet échantillon.
Une fenêtre fixe, 2025-01-01 puis 2025-12-31, en sort vers janvier
2027. Environ une requête datée toutes les 30 secondes, par adresse.
Horodatages en UTC. Colonnes : symbol, timestamp, symbol_id, open,
high, low, close, vwap, volume, puis d'autres.

1. Télécharger les barres. Afficher le nombre, la première date et la
   dernière. C'est déjà dans run : lancez le programme.

2. Rendements simples des Close, dans l'ordre des dates. Remplir
   simpleReturns. Il y a une valeur de moins que de barres : le
   premier jour n'a pas de veille.

3. Rendements logarithmiques. Remplir logReturns.

4. La moyenne de chaque série. Remplir mean.

5. L'écart-type de chaque série, diviseur n-1. Remplir stdDev.

6. La volatilité annualisée, à partir de l'écart-type des rendements
   log.

       sigma_annuel = sigma_quotidien * sqrt(252)

   Remplir annualizedVol.

Forme de l'affichage, une fois les fonctions remplies. Les dates et
les nombres changent avec le jour du téléchargement :

    NNN barres, du YYYY-MM-DD au YYYY-MM-DD
    simples   n=...  moyenne=0.00xxxx  ecart-type=0.00xxxx
    log       n=...  moyenne=0.00xxxx  ecart-type=0.00xxxx
    volatilite annuelle=0.00xxxx

Bonus. Moyenne mobile simple à 20 jours du Close, et à 50 jours.
Compter les jours où la moyenne de 20 est au-dessus de celle de 50.
Remplir sma, puis daysAbove. On observe. On ne fait pas de backtest.

    bonus : SMA20 > SMA50 sur N jours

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
	"math"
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

	// Étapes 2 à 6, puis le bonus. Chaque fonction renvoie 0 tant que
	// son TODO est vide : ce 0 n'est pas le résultat du marché.
	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}
	rs := simpleReturns(closes)
	rl := logReturns(closes)
	fmt.Printf("simples   n=%d  moyenne=%.6f  ecart-type=%.6f\n",
		len(rs), mean(rs), standardDeviation(rs))
	fmt.Printf("log       n=%d  moyenne=%.6f  ecart-type=%.6f\n",
		len(rl), mean(rl), standardDeviation(rl))
	fmt.Printf("volatilite annuelle=%.6f\n", annualizedVol(standardDeviation(rl)))
	fmt.Printf("bonus : SMA20 > SMA50 sur %d jours\n",
		daysAbove(sma(closes, 20), sma(closes, 50)))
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

// simpleReturns calcule le rendement simple de chaque clôture après la
// première.
//
//	R_t = P_t / P_{t-1} - 1
//
// La tranche renvoyée a une valeur de moins que closes : le premier
// jour n'a pas de veille. S'il y a moins de deux cours, renvoyer une
// tranche vide.
func simpleReturns(closes []float64) []float64 {
	result := make([]float64, 0)
	if len(closes) < 2 {
		return result
	}

	for index, close := range closes {
		if index == 0 {
			continue
		}
		yesterdayClose := closes[index-1]
		result = append(result, (close/yesterdayClose)-1)
	}
	return result
}

// logReturns calcule le rendement logarithmique de chaque clôture
// après la première.
//
//	r_t = ln(P_t / P_{t-1})
//
// Même longueur que simpleReturns. En Go, ln s'écrit math.Log, après
// avoir importé math. S'il y a moins de deux cours, renvoyer une
// tranche vide.
func logReturns(closes []float64) []float64 {
	result := make([]float64, 0)
	if len(closes) < 2 {
		return result
	}

	for index, close := range closes {
		if index == 0 {
			continue
		}
		yesterdayClose := closes[index-1]
		result = append(result, math.Log(close/yesterdayClose))
	}
	return result
}

// mean calcule la moyenne arithmétique : la somme divisée par le
// nombre de valeurs. Renvoyer 0 si xs est vide, pour ne pas diviser
// par zéro.
func mean(xs []float64) float64 {
	population := len(xs)
	if population == 0 {
		return 0.0
	}

	var sum float64
	for _, data := range xs {
		sum += data
	}

	return sum / float64(population)
}

// stdDev calcule l'écart-type, diviseur n-1.
//
//	écarts à la moyenne, carrés, somme, diviser par n-1, racine
//
// Renvoyer 0 s'il y a moins de deux valeurs : n-1 serait nul. En Go,
// la racine carrée s'écrit math.Sqrt.
func standardDeviation(xs []float64) float64 {
	population := len(xs)
	if population == 0 {
		return 0.0
	}

	mean := mean(xs)
	var sumSquaredDev float64
	for _, data := range xs {
		deviation := data - mean
		squaredDeviation := deviation * deviation
		sumSquaredDev += squaredDeviation
	}

	variance := sumSquaredDev / float64(population-1)
	return math.Sqrt(variance)
}

// annualizedVol passe de l'écart-type quotidien à l'écart-type annuel.
//
//	sigma_annuel = sigma_quotidien * sqrt(252)
//
// sqrt(252) s'écrit math.Sqrt(252).
func annualizedVol(dailySigma float64) float64 {
	return dailySigma * math.Sqrt(252)
}

// sma calcule la moyenne mobile simple de fenêtre w sur xs.
//
// Au jour i, pour i >= w-1, c'est la moyenne de xs[i-w+1] à xs[i].
// Les w-1 premiers jours n'ont pas encore assez de cours : y mettre
// math.NaN() (importer math) pour qu'on puisse les reconnaître.
// Renvoyer une tranche de la même longueur que xs.
func sma(xs []float64, w int) []float64 {
	result := make([]float64, 0)
	for i := range xs {
		if i < w-1 {
			result = append(result, math.NaN())
			continue
		}
		result = append(result, mean(xs[i-w+1:i+1]))
	}
	return result
}

// daysAbove compte les indices i où a[i] > b[i]. Ignorer les jours où
// a ou b vaut math.NaN : la moyenne mobile n'y est pas encore définie.
func daysAbove(a, b []float64) int {
	var above int
	for i := range a {
		if math.IsNaN(a[i]) || math.IsNaN(b[i]) {
			continue
		}

		if a[i] > b[i] {
			above++
		}
	}
	return above
}
