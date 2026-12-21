# Delete Lambda

`DELETE /api/v0/lambdas/{lambda_id}` deletes a lambda permanently. Its route stops being served at once.

Needs the owner role on the lambda's project. See [Authentication](../).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `lambda_id` | string | Lambda identifier |

## Example

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

`200` with the deleted lambda (the same object as [Get Lambda](../get-lambda/)).

## Errors

| Status | Body | Cause |
|--------|------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | No credentials |
| 403 | `{"error": {"code": "forbidden", ...}}` | The lambda belongs to another project, or the owner role is missing |
| 404 | `{"error": "Lambda '<id>' not found"}` | No lambda with that id |
| 502 | `{"error": "Could not delete the lambda"}` | The lambda could not be deleted from the database |
