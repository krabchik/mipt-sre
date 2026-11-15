# Скринкаст

[Ссылка](https://drive.google.com/file/d/1p9MfTyGHsDIQ9AmX7SVjiMJJhXjTZpEf/view?usp=sharing)

Таймкоды:
- 00:05 Содержание
- 00:15 Обзор манифестов
- 02:20 Применение манифестов
- 03:35 Сценарий 1. Удаление пода
- 05:19 Сценарий 2. Отказ готовности
- 07:39 Сценарий 3. Обновление
- 09:25 Границы гарантий

# Схема

Приложение: HTTP API на Go. В каждом инстансе есть внутренний флаг `isReady`
Эндпоинты:
- `GET /` - 200 hello, версия и hostname
- `GET /live` - 200
- `GET /ready` - 200 если `isReady`, 503 если `!isReady`. При запуске `isReady` равен `true`
- `POST /unready` - 200. Устанавливает `isReady` в `false`
- `POST /ready-on` - 200. Устанавливает `isReady` в `true`

Приложение собирается в контейнер через два этапа:
- На первом этапе сборка бинарника в образе с тулчейном
- На втором этапе запуск бинарника в минимальном образе
- Версия задается как аргумент сборки `APP_VERSION` и прокидывается через переменную окружения
- Делается `EXPOSE` 8080 порта, но порт можно переопределить через переменную окружения `APP_PORT` при запуске контейнера

Приложение разворачивается при помощи Deployment:
- 3 реплики
- liveness (`/live`) и readiness (`/ready`) пробы
- requests и limits по cpu и memory
- Стратегия RollingUpdate с maxUnavailable и maxSurge
- У подов открывается 8080 порт

Доступ к приложению обеспечивается Service:
- Протокол TCP
- 80 порт внутри кластера
- Порты подов определяются по Deployment
- 30080 порт NodePort чтобы тестировать извне кластера

Путь запроса: Service (NodePort) -> Под -> Контейнер -> HTTP сервер

# Сборка

Версия API задается через переменную окружения при сборке. Запускать из homework/hw1/app

```
$ docker build -f Dockerfile -t api:v1 --build-arg APP_VERSION=v1 .
$ docker build -f Dockerfile -t api:v2 --build-arg APP_VERSION=v2 .

$ minikube image load api:v1
$ minikube image load api:v2
```

# Деплой

Запустить Deployment (по умолчанию образ `api:v1`) и Service

```
$ kubectl apply -f kubernetes/deployment.yml
$ kubectl apply -f kubernetes/service.yml
```

Поменять версию образа

```
$ kubectl set image deployment/api-deployment api=api:v1
```

# Версии инструментов

## Docker

Docker Desktop: 4.97.0
Engine version: 29.9.2

## kubectl

Client Version: v1.37.2
Kustomize Version: v5.8.1
Server Version: v1.37.0

## minikube

minikube version: v1.39.0

## OS

Ubuntu 26.04 (WSL)

## Python

Python 3.14.4
requests (Python пакет) 2.32.5

# Сценарии

Начальное состояние для всех сценариев: запущены Deployment и Service, все поды ready, все поды имеют образ api:v1

Прокинут порт NodePort на хост

```
$ minikube service api-service --url
http://127.0.0.1:32777
```

Запущена нагрузка

```
$ python3 load/load.py http://localhost:32777
```

## Удаление pod

Смотрим имя пода

```
$ kubectl get pods -w
NAME                             READY   STATUS    RESTARTS   AGE
api-deployment-88b47d74d-4c78w   1/1     Running   0          37m
api-deployment-88b47d74d-cj666   1/1     Running   0          37m
api-deployment-88b47d74d-lh8zc   1/1     Running   0          37m
```

В другом терминале удаляем выбранный под

```
$ kubectl delete pod api-deployment-88b47d74d-4c78w 
pod "api-deployment-88b47d74d-4c78w" deleted from default namespace
```

В первом терминале появляются строки

```
api-deployment-88b47d74d-4c78w   1/1     Terminating   0          37m
api-deployment-88b47d74d-7tpkx   0/1     Pending       0          0s
api-deployment-88b47d74d-4c78w   1/1     Terminating   0          37m
api-deployment-88b47d74d-7tpkx   0/1     Pending       0          0s
api-deployment-88b47d74d-7tpkx   0/1     ContainerCreating   0          0s
api-deployment-88b47d74d-7tpkx   0/1     ContainerCreating   0          1s
api-deployment-88b47d74d-7tpkx   0/1     Running             0          1s
api-deployment-88b47d74d-4c78w   0/1     Completed           0          37m
api-deployment-88b47d74d-4c78w   0/1     Completed           0          37m
api-deployment-88b47d74d-4c78w   0/1     Completed           0          37m
api-deployment-88b47d74d-7tpkx   1/1     Running             0          8s
api-deployment-88b47d74d-7tpkx   1/1     Running             0          8s
```

В логах нагрузки

```
2026-11-15 19:26:41.520003 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-4c78w'
2026-11-15 19:26:41.625170 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-cj666'
2026-11-15 19:26:41.728870 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 19:26:41.834695 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-cj666'
2026-11-15 19:26:41.936744 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-cj666'
2026-11-15 19:26:42.039015 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-lh8zc'
...
2026-11-15 19:26:49.948604 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-lh8zc'
2026-11-15 19:26:50.061629 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-7tpkx'
2026-11-15 19:26:50.164223 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-lh8zc'
2026-11-15 19:26:50.268706 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-7tpkx'
```

То есть ReplicaSet (в составе Deployment) создаёт новый под автоматически, если текущее число реплик меньше требуемого

## Отказ готовности

Смотрим поды

```
$ kubectl get pods
NAME                             READY   STATUS    RESTARTS   AGE
api-deployment-88b47d74d-7tpkx   1/1     Running   0          16m
api-deployment-88b47d74d-cj666   1/1     Running   0          53m
api-deployment-88b47d74d-lh8zc   1/1     Running   0          53m

$ kubectl get endpointslice
NAME          ENDPOINTS                                            AGE
api-service   10.244.0.92:8080,10.244.0.93:8080,10.244.0.95:8080   22h
kubernetes    192.168.49.2:8443                                    6d23h
```

Выполняем запрос POST /unready

```
$ curl -X POST http://localhost:32777/unready
```

Проверяем поды. Запрос попал на под api-deployment-6d7f78445f-8k424 (`READY 0/1`). Его IP удалился из endpoints

```
$ kubectl get pods
NAME                             READY   STATUS    RESTARTS   AGE
api-deployment-88b47d74d-7tpkx   1/1     Running   0          19m
api-deployment-88b47d74d-cj666   0/1     Running   0          57m
api-deployment-88b47d74d-lh8zc   1/1     Running   0          57m

$ kubectl get endpoints
NAME          ENDPOINTS                           AGE
api-service   10.244.0.92:8080,10.244.0.95:8080   22h
kubernetes    192.168.49.2:8443                   6d23h
```

Возвращаем `isReady` пода в `true` через запрос внутри пода

```
$ kubectl exec api-deployment-6d7f78445f-8k424 -- wget -qO- --post-data="" http://localhost:8080/ready-on
```

Проверяем поды. Все READY, рестартов не было

```
$ kubectl get pods
NAME                             READY   STATUS    RESTARTS   AGE
api-deployment-88b47d74d-7tpkx   1/1     Running   0          17m
api-deployment-88b47d74d-cj666   1/1     Running   0          55m
api-deployment-88b47d74d-lh8zc   1/1     Running   0          55m

$ kubectl get endpoints
NAME          ENDPOINTS                                            AGE
api-service   10.244.0.92:8080,10.244.0.93:8080,10.244.0.95:8080   22h
kubernetes    192.168.49.2:8443                                    6d23h
```

Лог пода. После прихода `POST /unready` прошло некоторое время, пока readiness проба не проверила состояние, из-за чего на под приходили запросы. После проверки `/ready` видимо потребовалось чтобы Service (а точнее endpoint slice) обновился и перестал роутить запросы на под. После `POST /ready-on` и readiness пробы (теперь успешной), запросы стали приходить

```
2026/11/15 16:59:16 GET /
2026/11/15 16:59:16 GET /
2026/11/15 16:59:16 POST /unready
2026/11/15 16:59:17 GET /
2026/11/15 16:59:17 GET /
2026/11/15 16:59:17 GET /
2026/11/15 16:59:17 GET /
2026/11/15 16:59:17 GET /
2026/11/15 16:59:17 GET /live
2026/11/15 16:59:18 GET /
2026/11/15 16:59:18 GET /
2026/11/15 16:59:19 GET /ready
2026/11/15 16:59:19 GET /
2026/11/15 16:59:20 GET /
2026/11/15 16:59:20 GET /live
2026/11/15 16:59:21 GET /
2026/11/15 16:59:21 GET /
2026/11/15 16:59:21 GET /
2026/11/15 16:59:22 GET /ready
2026/11/15 16:59:22 GET /
2026/11/15 16:59:23 GET /
2026/11/15 16:59:23 GET /live
2026/11/15 16:59:24 GET /
2026/11/15 16:59:24 GET /
2026/11/15 16:59:24 GET /
2026/11/15 16:59:25 GET /ready
2026/11/15 16:59:25 GET /ready
2026/11/15 16:59:25 GET /
2026/11/15 16:59:26 GET /live
2026/11/15 16:59:28 GET /ready
2026/11/15 16:59:29 GET /live
2026/11/15 16:59:31 GET /ready
2026/11/15 16:59:32 GET /live
2026/11/15 16:59:34 GET /ready
2026/11/15 16:59:35 GET /live
2026/11/15 16:59:36 POST /ready-on
2026/11/15 16:59:37 GET /ready
2026/11/15 16:59:37 GET /
2026/11/15 16:59:37 GET /
2026/11/15 16:59:37 GET /
2026/11/15 16:59:38 GET /
2026/11/15 16:59:38 GET /
^CВсего запросов:  212
Успешно: 212 (100.00%)
Ошибок нет
```

## Обновление

Смотрим поды и их образы (api:v1)

```
$ kubectl get pods
NAME                              READY   STATUS    RESTARTS   AGE
api-deployment-6d7f78445f-7fpgq   1/1     Running   0          17s
api-deployment-6d7f78445f-kgktl   1/1     Running   0          17s
api-deployment-6d7f78445f-tmmwk   1/1     Running   0          17s

$ kubectl get pods -o=jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.containers[0].image}{"\n"}{end}'
api-deployment-6d7f78445f-7fpgq api:v1
api-deployment-6d7f78445f-kgktl api:v1
api-deployment-6d7f78445f-tmmwk api:v1
```

Текущие логи нагрузки

```
2026-11-15 20:08:18.685390 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-7fpgq'
2026-11-15 20:08:18.795281 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:18.903466 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-7fpgq'
2026-11-15 20:08:19.010459 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-kgktl'
```

Меняем версию образа на v2

```
$ kubectl set image deployment/api-deployment api=api:v2
```

В логах нагрузки видим постепенную смену версий и ошибки разрыва соединения. Сначала начали удаляться два v1 пода, прошли ошибки. Потом, когда два v2 пода поднялись, удалился третий v1 под и снова прошли ошибки. После этого остались три v2 пода

```
2026-11-15 20:08:50.113334 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:50.219215 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-7fpgq'
2026-11-15 20:08:50.322376 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-7fpgq'
2026-11-15 20:08:50.425730 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:50.528471 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:50.630215 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:50.734026 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:50.837075 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:50.940340 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:51.041708 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:51.143987 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:51.245785 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:51.348367 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
...
2026-11-15 20:08:57.844760 GET http://localhost:32777  200 b'hello\nversion: v1\nhostname: api-deployment-6d7f78445f-tmmwk'
2026-11-15 20:08:57.947258 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:58.051895 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:58.159642 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:58.264926 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:58.372838 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:58.479159 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:58.583599 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:58.687941 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:58.791677 GET http://localhost:32777  ERROR ConnectionError ('Connection aborted.', ConnectionResetError(104, 'Connection reset by peer'))
2026-11-15 20:08:58.895254 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:59.001908 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-gkh96'
2026-11-15 20:08:59.108384 GET http://localhost:32777  200 b'hello\nversion: v2\nhostname: api-deployment-88b47d74d-d5789'
^CВсего запросов:  188
Успешно: 179 (95.21%)
Ошибки по типам:
  ConnectionError: 9 (4.79%)
Всего ошибок: 9 (4.79%)
```

Проверяем образы подов (стали v2)

```
$ kubectl get pods
NAME                             READY   STATUS    RESTARTS   AGE
api-deployment-88b47d74d-d5789   1/1     Running   0          3m6s
api-deployment-88b47d74d-gkh96   1/1     Running   0          3m6s
api-deployment-88b47d74d-m9rb4   1/1     Running   0          3m6s

$ kubectl get pods -o=jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.containers[0].image}{"\n"}{end}'
api-deployment-88b47d74d-d5789  api:v2
api-deployment-88b47d74d-gkh96  api:v2
api-deployment-88b47d74d-m9rb4  api:v2
```

# Границы гарантий

- При отказе узла Deployment обнаружит, что количество подов не соответствует требуемому количеству реплик, а нода, на которой были развернуты поды недоступна. Если бы была еще одна, живая нода, то на ней запустились бы недостающие поды. Т.к. второй ноды у меня нет, то в Deployment установился бы статус, что деплой не удался. Для корректной работы нужно добавить работающую вторую ноду или исправить первую
- При ошибке в обеих версиях (не проходят пробы readiness) при деплое v1 при истечении дедлайна деплой будет помечен неудачным. При выкатке v2 произойдет то же самое, поды обновятся, но в Endpoint Slice не попадут. Если не проходит liveness, то поды будут рестартоваться бесконечно. Откаты не помогут, если предыдущая версия тоже сломана. Нужно исправить образ или выкатить новый с фиксом
- При логической ошибке (приложение некорректно работает, но отдает живие пробы) k8s не стал бы ничего делать. В логах могли бы появиться сообщения об ошибках, могли бы быть отправлены алерты, в зависимости от реализации приложения. Нужно изменить как генерируются пробы или добавить дополнительную систему, которая будет отслеживать что-то кроме проб и откатывать версию при необходимости
- При удалении пода ReplicaSet это увидит и создаст новый под (сценарий 1)
- При eviction поды на старой ноде завершаются, а на другой ноде создаются. PDB позволяет замедлить этот процесс так, чтобы в любой момент были живые поды в определенном количестве
- `terminationGracePeriodSeconds` дает время поду на завершение, но не позволяет этому процессу быть слишком долгим (например если при завершении приложение зависло)
- `preStop` дает Service время убрать под из Endpoint Slice, прежде чем под получит сигнал и не сможет обрабатывать запросы