# Objective: Authenticating Client with server

When app interacts with the server for the first time, server creates person and sends person id to app for futher communication.

#### Problem

Anyone with person id can able to get person details indefinitely

#### Solution: Create a JWT with person_id and expiration_time as payload . Send the JWT to client

##### Flow

- Client requests server for Person creation along with device_id
- Server creates person. Create's JWT with person_id and expiration_time as payload.
- Server send the JWT to client
- Client uses JWT for further communications along with device_id header
- Server parses JWT and compares device_id along with JWT validation

### JWT contents

- pid(person_id)
- exp(expiration_time)
- iat(issued_at_time)
- did(device_id)

#### Problem: Token expiration. Once token expires, client needs to re-authenticate with server, which is difficult in our case(as we are not using any password authentication mechanism and we don't want to ask user to re-authenticate)

##### Solution (Temporary)

Client requests for new token by sending device_id in header, Server creates new JWT with the details by checking device_id in person details
