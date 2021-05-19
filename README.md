How to run the Eats Codelab
========================

Follow steps in codelabs:
https://codelabs.uberinternal.com/permalink/cadence-complexwf

Hello world example:
```
make bins

# start the cadence worker
./bins/helloworld_worker

# start the workflow
./bins/helloworld_starter

```

Cron example:
```
make bins

# start the cadence worker
./bins/cron_worker

# start the workflow
./bins/cron_starter

```

Eats example:
Start cadence server locally

```
make bins

# start the cadence worker
./bins/eats_worker

# start the web server
./bins/eats_server

```

Goto localhost:8090/bistro for demo

To directly use the complete example:
```
# copy paste the complete example
make complete-example
# compile
make bins
```