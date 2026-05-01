#!/bin/bash

# Create directory structure for static files
mkdir -p www/{js,css,webfonts,images}

# Create sample files
echo "console.log('MuhiServe is running!');" > www/js/app.js
echo "body { margin: 0; }" > www/css/style.css

echo "Directory structure created successfully!"
