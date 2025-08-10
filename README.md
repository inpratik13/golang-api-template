# cuset-server

## Start local MongoDB

```bash
mongod --dbpath=../db/
```

## Running the server

To run the server, you can use the following command:

```bash
go run main.go
```

By default, the server will run in the `development` environment. To run the server in a different environment, you can set the `GO_ENV` environment variable.

For example, to run the server in the `staging` environment, you can use the following command:

```bash
GO_ENV=staging go run main.go
```

And to run the server in the `production` environment, you can use the following command:

```bash
GO_ENV=production go run main.go
```