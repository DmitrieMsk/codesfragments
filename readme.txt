запускаем БД в контейнере
    docker run --name codesfragmentsDB -p 5432:5432 -e POSTGRES_USER=dmitriemoskvin -e POSTGRES_PASSWORD=0000 -e POSTGRES_DB=codesfragments -d postgres:14
подключились проверили базу внутри контейнера
    psql -U dmitriemoskvin -d codesfragments
создали бд в контейнере
    CREATE TABLE test_table2 (id serial primary key, name varchar, age int32, city varchar);
вставили пользователя
    INSERT INTO test_table2 (name, age, city) VALUES ('dima1', 21, 'omsk1');
проверили пользователя
    SELECT * from test_table2;
делать запрос на 8000 порт!!
