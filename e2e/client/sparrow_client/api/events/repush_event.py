from http import HTTPStatus
from typing import Any
from urllib.parse import quote

import httpx

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.error_model import ErrorModel
from ...models.repush_event_options import RepushEventOptions
from ...models.repush_event_output_body import RepushEventOutputBody
from ...types import UNSET, Response, Unset


def _get_kwargs(
    event_id: str,
    *,
    body: RepushEventOptions | Unset = UNSET,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "post",
        "url": "/v1/events/{event_id}:repush".format(
            event_id=quote(str(event_id), safe=""),
        ),
    }

    if not isinstance(body, Unset):
        _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx.Response
) -> ErrorModel | RepushEventOutputBody | None:
    if response.status_code == 200:
        response_200 = RepushEventOutputBody.from_dict(response.json())

        return response_200

    if response.status_code == 400:
        response_400 = ErrorModel.from_dict(response.json())

        return response_400

    if response.status_code == 404:
        response_404 = ErrorModel.from_dict(response.json())

        return response_404

    if response.status_code == 409:
        response_409 = ErrorModel.from_dict(response.json())

        return response_409

    if response.status_code == 422:
        response_422 = ErrorModel.from_dict(response.json())

        return response_422

    if response.status_code == 500:
        response_500 = ErrorModel.from_dict(response.json())

        return response_500

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx.Response
) -> Response[ErrorModel | RepushEventOutputBody]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    event_id: str,
    *,
    client: AuthenticatedClient | Client,
    body: RepushEventOptions | Unset = UNSET,
) -> Response[ErrorModel | RepushEventOutputBody]:
    """Replay a single pushed event occurrence

     Pushes a stored event occurrence again: creates a new event occurrence (new event_id) with the same
    consumer, event type, payload, labels, metadata and deadline (ttl_seconds sets a new one instead),
    validates the payload against the current schema, and fans it out to the subscriptions that match
    now. The original occurrence and its deliveries are unchanged. Not idempotent: each call creates
    another event. To resend one existing delivery instead, retry the delivery.

    404 when the event does not exist; 409 when its deadline has passed and no ttl_seconds is given; the
    same errors as pushEvent when the event type is now inactive or unregistered.

    Portal tokens: not allowed.

    Args:
        event_id (str): Event occurrence id (UUID).
        body (RepushEventOptions | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[ErrorModel | RepushEventOutputBody]
    """

    kwargs = _get_kwargs(
        event_id=event_id,
        body=body,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    event_id: str,
    *,
    client: AuthenticatedClient | Client,
    body: RepushEventOptions | Unset = UNSET,
) -> ErrorModel | RepushEventOutputBody | None:
    """Replay a single pushed event occurrence

     Pushes a stored event occurrence again: creates a new event occurrence (new event_id) with the same
    consumer, event type, payload, labels, metadata and deadline (ttl_seconds sets a new one instead),
    validates the payload against the current schema, and fans it out to the subscriptions that match
    now. The original occurrence and its deliveries are unchanged. Not idempotent: each call creates
    another event. To resend one existing delivery instead, retry the delivery.

    404 when the event does not exist; 409 when its deadline has passed and no ttl_seconds is given; the
    same errors as pushEvent when the event type is now inactive or unregistered.

    Portal tokens: not allowed.

    Args:
        event_id (str): Event occurrence id (UUID).
        body (RepushEventOptions | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        ErrorModel | RepushEventOutputBody
    """

    return sync_detailed(
        event_id=event_id,
        client=client,
        body=body,
    ).parsed


async def asyncio_detailed(
    event_id: str,
    *,
    client: AuthenticatedClient | Client,
    body: RepushEventOptions | Unset = UNSET,
) -> Response[ErrorModel | RepushEventOutputBody]:
    """Replay a single pushed event occurrence

     Pushes a stored event occurrence again: creates a new event occurrence (new event_id) with the same
    consumer, event type, payload, labels, metadata and deadline (ttl_seconds sets a new one instead),
    validates the payload against the current schema, and fans it out to the subscriptions that match
    now. The original occurrence and its deliveries are unchanged. Not idempotent: each call creates
    another event. To resend one existing delivery instead, retry the delivery.

    404 when the event does not exist; 409 when its deadline has passed and no ttl_seconds is given; the
    same errors as pushEvent when the event type is now inactive or unregistered.

    Portal tokens: not allowed.

    Args:
        event_id (str): Event occurrence id (UUID).
        body (RepushEventOptions | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[ErrorModel | RepushEventOutputBody]
    """

    kwargs = _get_kwargs(
        event_id=event_id,
        body=body,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    event_id: str,
    *,
    client: AuthenticatedClient | Client,
    body: RepushEventOptions | Unset = UNSET,
) -> ErrorModel | RepushEventOutputBody | None:
    """Replay a single pushed event occurrence

     Pushes a stored event occurrence again: creates a new event occurrence (new event_id) with the same
    consumer, event type, payload, labels, metadata and deadline (ttl_seconds sets a new one instead),
    validates the payload against the current schema, and fans it out to the subscriptions that match
    now. The original occurrence and its deliveries are unchanged. Not idempotent: each call creates
    another event. To resend one existing delivery instead, retry the delivery.

    404 when the event does not exist; 409 when its deadline has passed and no ttl_seconds is given; the
    same errors as pushEvent when the event type is now inactive or unregistered.

    Portal tokens: not allowed.

    Args:
        event_id (str): Event occurrence id (UUID).
        body (RepushEventOptions | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        ErrorModel | RepushEventOutputBody
    """

    return (
        await asyncio_detailed(
            event_id=event_id,
            client=client,
            body=body,
        )
    ).parsed
