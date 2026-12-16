## An idempotency key is a unique client-generated value sent with a request so the server can recognize retries and execute the operation only once

## It's typically carried in an Idempotency-Key header on POST and PATCH calls, which are non-idempotent by default

## The Request                          The Ans

|   Same key,Same Request,Finished      run it -     store the status and the body we sent
|   Same key,Different Request          422: Idempotency-Key-Refused= a key names one operation
|   Same key,first one still running   429 request_in_progress  try again in a moment
|   The request failed                 nothing is stored - the key is released and can be used again
|
