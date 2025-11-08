#!/bin/bash

# Test script for uploading music to the API

# Example 1: Upload music with all fields
echo "=== Uploading music file ==="
curl -X POST http://localhost:4000/musics \
  -F "file=@/path/to/your/music.mp3" \
  -F "title=Bohemian Rhapsody" \
  -F "artist=Queen" \
  -F "album=A Night at the Opera" \
  -F "genre=Rock" \
  -F "year=1975" \
  -F "length=354"

echo -e "\n\n=== Getting all music ==="
curl http://localhost:4000/musics

echo -e "\n"
