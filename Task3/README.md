# 3. Kubernetes

Запустил в Minikube три копии простого сайта. В каждом поде BusyBox при старте записывает имя пода в `index.html` и запускает http сервер.

Внутри кластера все три пода доступны через сервис `meow` (ClusterIP). На входе стоит Caddy. Он принимает запросы через `gateway` (LoadBalancer) и отправляет их на `meow:80`.

## Запуск

```sh
cd Task3
minikube start -p cats --driver=docker --memory=2200mb --cpus=2
kubectl --context cats apply -f manifests
```

Во втором терминале запускаем туннель и оставляем его работать.

```sh
minikube tunnel -p cats
```

## Проверка

В первом терминале смотрим, сколько реплик поднялось и какой IP получил `gateway`.

```console
$ kubectl get deploy
NAME      READY   UP-TO-DATE   AVAILABLE   AGE
gateway   1/1     1            1           47s
meow      3/3     3            3           47s
$ kubectl get svc gateway meow
NAME      TYPE           CLUSTER-IP     EXTERNAL-IP   PORT(S)          AGE
gateway   LoadBalancer   10.98.75.55    127.0.0.1     8090:32637/TCP   47s
meow      ClusterIP      10.99.174.81   <none>        80/TCP           47s
```

У меня туннель открылся на `127.0.0.1`. Несколько раз отправил один и тот же запрос с ноутбука.

```console
$ curl 127.0.0.1:8090
meow from meow-84b6b6d755-smf2l
$ curl 127.0.0.1:8090
meow from meow-84b6b6d755-29fwf
$ curl 127.0.0.1:8090
meow from meow-84b6b6d755-29fwf
$ curl 127.0.0.1:8090
meow from meow-84b6b6d755-dcj7h
```

Видно, что ответили все три пода. Два запроса подряд попали в один и тот же под.

## Остановка

В терминале с туннелем нажимаем Ctrl+C, потом удаляем кластер.

```sh
minikube delete -p cats
```
