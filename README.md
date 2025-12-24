# Abshar



## Getting started

For run locally please flow these steps

Step 1:
```
git clone https://github.com/yaghubi-asiye/abshar-test.git
```
Step 2:
```
cd abshar-test
```

Step 3:
```
sudo docker build -t abshar-test .
```

Step 4:
```

sudo docker run -p 8080:8080 abshar-test 
```

Step 5:
```

curl "http://localhost:8080/distance-cost?lat1=35.704965&lng1=51.355551&lat2=35.720104&lng2=51.399038"
```

