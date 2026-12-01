; Исходный массив в ячейках 100–102
load 13
write 100
load 810
write 102

; Проверка, что ноль из ячейки 101 перезаписывает значение в ячейке 201
load 99
write 201

; Копирование в ячейки 200–202
load 100
read
write 200
load 101
read
write 201
load 102
read
write 202
