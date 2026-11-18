COMPOSE = docker compose -f deploy/compose.yml
VERSION ?= dev

all: build up

build:
	VERSION=$(VERSION) $(COMPOSE) build

up:
	VERSION=$(VERSION) $(COMPOSE) up --build -d

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

clean: down

fclean: clean
	$(COMPOSE) down --rmi all --volumes --remove-orphans
	rm -rf apps/web/dist apps/api/bin

re: fclean all

.PHONY: all build up down logs clean fclean re