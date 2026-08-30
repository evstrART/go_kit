# Test containers
## What is it?
This package can be used for executing unit tests if you need dependencies like Postgres, Redis, Rabbit MQ.

Now it provide only general containers. Later we will add configs for every container.
## How it works?
This package use docker containers. You don't need any running containers just working Docker in your host.
## Usage of this package
You can see using in kc_go_kit packages: redis, postgres, rabbit MQ.
## Know issues
**Issue**: sometimes test containers can fail without reason (e.g. context deadline exceeded).

**Solution**: try to use -p flag in your tests. Always flag values such as 2, 3 can help you (4 and more always have the same issue but you can try it). In the worst case you can use -p=1 and it can help you. Of course, this solution will slow your tests.