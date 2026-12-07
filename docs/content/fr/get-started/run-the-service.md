---
title: Lancer le service
description: "Construisez l'image de conteneur, démarrez-la avec les identifiants de l'App et un jeton d'API, et laissez GitHub joindre /webhook."
translationKey: get-started-run-the-service
weight: 2
---

Aucune image de conteneur n'est encore publiée : construisez-en une à partir
de ce dépôt. Il vous faut Docker et les trois valeurs obtenues dans
[Enregistrer l'App](../register-the-app/).

## Construire l'image {#build-the-image}

```bash
git clone https://github.com/Depthmark/repositories-settings.git
cd repositories-settings
make docker        # construit repo-settings:local
```

## Le démarrer {#start-it}

```bash
export APP_ID="123456"
export PRIVATE_KEY="$(cat /chemin/vers/cle-privee.pem)"
export WEBHOOK_SECRET="le secret choisi à l'enregistrement de l'App"
export API_TOKEN="$(openssl rand -hex 32)"

docker run -d --name repo-settings -p 8080:8080 \
  -e APP_ID -e PRIVATE_KEY -e WEBHOOK_SECRET -e API_TOKEN \
  repo-settings:local

curl -s http://localhost:8080/healthz   # {"status":"ok"}
```

Le service s'arrête au démarrage quand l'une de ces variables manque, plutôt
que de fonctionner sans authentification : voir
[Configuration](../../reference/configuration/#required). `API_TOKEN` est
l'identifiant d'API le plus simple. Pour un workflow qui appelle l'API,
préférez `OIDC_AUDIENCE`, qui limite chaque appel au dépôt dans lequel il
s'exécute : voir [Authentification de l'API](../../reference/api/#api-authentication).

## Laisser GitHub joindre le webhook {#let-github-reach-the-webhook}

GitHub livre les événements à l'URL de webhook que vous avez enregistrée.
Cette URL doit atteindre `/webhook` sur le port 8080 du conteneur : placez le
service derrière votre ingress ou, pour un essai, derrière un tunnel vers
`localhost:8080`. Une livraison qui ne porte pas un `X-Hub-Signature-256`
valide pour `WEBHOOK_SECRET` est refusée.

Sur Kubernetes, le [chart Helm](../../integrations/helm-chart/networking/#publish-the-webhook)
publie `/webhook` avec un Ingress ou une HTTPRoute.

La page de paramètres **Advanced** de l'App liste chaque livraison et la
réponse du service : c'est le moyen le plus rapide de vérifier que les deux
se parlent.

Ensuite : [Gérer un dépôt](../manage-a-repository/).
