## Implementation for a URL shortener feature

1. Read the URL from the user
2. Create a short code 
    - Grab the current UNIX timestamp in nanoseconds using the package and 
    the time.Now().UnixNano() function 
    - Convert the timestamp integer ( int64 ) to a byte slice.
    - Encode the timestamp, represented as a byte slice to a string using base64 encoding.
3. The returned string will be a bit long with similar first characters, so we take all the chars from the 16th characters to the last one, we also drop the two last characters since they always end with == suffix chars (e.g: ``)
4. Store a key-value in Redis with the new generated short code as a key and the original URL as a value ( {shortcode: url} )
5. Return the short code to our UI to show it to the user.