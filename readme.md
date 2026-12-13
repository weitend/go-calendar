# Бэкенд Роадмап (Golang)

## Регламент работы с ветками в репозитории

### Шаг 1. Создание личной ветки

```
# Актуализируйте ветку main локально
git checkout main
git pull origin main

# Создайте личную ветку (шаблон: <your_username>)
git checkout -b artdimitrov
git push -u origin artdimitrov
```

### Шаг 2. Создание ветки под конкретную задачу

Все последующие ветки **делаются** строго **от вашей личной ветки**, а не от main.

```
# Переключитесь на личную ветку и актуализируйте её локально
git checkout artdimitrov
git pull origin artdimitrov

# Создайте ветку под задачу (шаблон: <your_username-moduleX/taskY>)
git checkout -b artdimitrov-module4/task15
```

### Шаг 3. Создание Pull Request (PR)

Когда задача готова, создавайте PR в личную ветку.

Например:

• Откуда (Source): artdimitrov-module4/task15

• Куда (Target): artdimitrov (**не в main!**)

💡 **Важно знать**

• Не бойтесь ошибаться и экспериментировать. Практикуйтесь!

• Что-то пошло не так? Есть вопросы? Пишите в чат — разберемся вместе.