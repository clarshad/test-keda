## Test AutoScaling

Push messages into redis

```
kubectl run -i --rm redis-cli --image=redis --restart=Never -n demo -- \
redis-cli -h redis rpush myqueue "job1" "job2" "job3" "job4" "job5" "job6" "job7"
```