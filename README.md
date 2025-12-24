# Clone Project Repository
git clone git@github.com:yaghubi-asiye/abshar-test.git
cd abshar-test

# Build Docker image
sudo docker build -t abshar-test .

# Run Docker container with .env file
sudo docker run -p 8080:8080 --env-file .env abshar-test

# Test API endpoint
curl "http://localhost:8080/distance-cost?lat1=35.704965&lng1=51.355551&lat2=35.720104&lng2=51.399038"

