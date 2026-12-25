# DDIA HW-4

## Запуск

Из `hw-4` выполнить `make up`. При первом запуске пароли ClickHouse создаются в `secrets/`.
После завершения `hdfs-init` выполнять остальные команды во втором терминале из `hw-4`.
`make down` останавливает стенд и сохраняет тома.

## Hadoop и MapReduce

Hadoop Streaming работает в локальном режиме и читает CSV из HDFS. При размере блока 32 МиБ
файл из 5 млн строк занял 7 блоков. В каждой тысячной строке оставлен только `event_id`,
поэтому `BadRows` равен 5000.

```sh
make fsck
```

![hdfs fsck -files -blocks -locations](docs/screenshots/blocks.png)

```sh
make plain
make combined
```

![Map output records, Reduce input records, BadRows](docs/screenshots/counters.png)

В обоих запусках `Map output records` равен 4 995 000. Combiner работает после mapper
и суммирует количество событий и `amount` по типам внутри каждого блока. Семь mapper передали
по пять итогов, поэтому `Reduce input records` снизился с 4 995 000 до 35. Результаты совпали.

**Гипотеза.** После остановки одного DataNode у каждого блока останутся две доступные реплики.
Когда NameNode заметит отказ, fsck покажет недореплицированные блоки. Файл останется доступен
для чтения, MapReduce отработает с тем же результатом. После возврата узла число доступных
реплик снова вырастет до трёх.

```sh
./experiment datanode
```

![datanode-3, fsck, MapReduce](docs/screenshots/datanode.png)

После остановки `datanode-3` у всех семи блоков осталось по две реплики. Файл прочитался целиком,
MapReduce вернул те же результаты. После запуска узла у каждого блока снова три реплики.

## ClickHouse

В ClickHouse загружено 10 млн событий за сентябрь–ноябрь 2026 года. Партиции соответствуют месяцам.
Ключ сортировки начинается с `event_type`, поэтому при выборке покупок можно пропустить гранулы
без `purchase`. Запросы выполняются от `analyst_ro`.

```sh
make hourly
make top
make quantiles
```

![toStartOfHour, event_type, count](docs/screenshots/hourly.png)

![purchase, sum(amount), LIMIT 10](docs/screenshots/top.png)

![quantiles 0.5, 0.9, 0.99](docs/screenshots/quantiles.png)

## Redis

В Redis весь рейтинг хранится в одном sorted set. Вытеснение ключа удалило бы рейтинг целиком,
поэтому при лимите 64 МиБ выбрана политика `noeviction`. При нехватке памяти запись вернёт ошибку.
Для восстановления включён AOF.

```sh
make load
./experiment redis
```

![redis-benchmark](docs/screenshots/load.png)

![INFO commandstats, ZCARD, ZRANGE](docs/screenshots/scores.png)

`redis-benchmark` выполнил 100 000 обновлений через `ZADD INCR` и 100 000 чтений топа через
`ZREVRANGE`. Ещё один вызов `ZREVRANGE` выводит топ после теста. После перезапуска Redis
контрольная сумма рейтинга совпала.

![AOF, ZREVRANGE, sha256sum](docs/screenshots/aof.png)
