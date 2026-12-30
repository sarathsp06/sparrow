from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.delivery_item_error_category import DeliveryItemErrorCategory
from ..models.delivery_item_status import DeliveryItemStatus
from ..types import UNSET, Unset

T = TypeVar("T", bound="DeliveryItem")


@_attrs_define
class DeliveryItem:
    """
    Attributes:
        attempt_count (int): Number of delivery attempts made so far, including earlier rounds before a manual retry.
        created_at (datetime.datetime): When the delivery was created by fan-out, RFC3339.
        delivery_id (str): Delivery id (UUID).
        event_id (str): Pushed event occurrence this delivery originated from.
        max_attempts (int): Attempts allowed per round before the delivery is marked failed: the webhook's max_retries +
            1 when the delivery was created. A manual retry starts a new round.
        status (DeliveryItemStatus): Current delivery status. pending: queued for its first attempt (or re-queued by a
            retry). sending: an attempt is in flight. retrying: an attempt failed and another is scheduled (next_retry_at).
            success: an attempt got an expected status code. failed: attempts exhausted, or a non-retryable error such as
            template_error. expired: the event's ttl_seconds passed before the attempt. paused: held because the webhook or
            subscription was paused; not attempted until retried.
        webhook_id (str): Webhook this delivery was sent to.
        schema (str | Unset): A URL to the JSON Schema for this object.
        consumer (str | Unset): Consumer of the webhook. Set in delivery listings.
        error_category (DeliveryItemErrorCategory | Unset): Outcome classification of the most recent attempt, used to
            decide retryability. server_error (5xx), timeout, connection_refused, network_error and rate_limited (429) are
            retried; client_error (other 4xx), dns_error, tls_error and unexpected_status (a 2xx/3xx not in
            expected_status_codes) are not. template_error means the subscription's transform failed to render; it is not
            retried automatically and does not count against the webhook's health.
        error_message (str | Unset): Human-readable failure reason from the most recent attempt.
        event_name (str | Unset): Event type of that occurrence, e.g. order.created. Set in delivery listings.
        expires_at (datetime.datetime | Unset): The event's deadline, from its ttl_seconds, RFC3339: no attempt starts
            after it, and the delivery expires instead. Absent when the event has no TTL. A manual retry of a delivery that
            is not paused ignores it.
        last_attempted_at (datetime.datetime | Unset): Timestamp of the most recent attempt, RFC3339.
        next_retry_at (datetime.datetime | Unset): Timestamp of the next scheduled retry, RFC3339, if one is pending.
        response_body (str | Unset): Endpoint response body from the most recent attempt: up to 1 KiB, or up to
            SPARROW_MAX_CAPTURED_RESPONSE_BYTES when the webhook has capture_response_body.
        response_code (int | Unset): HTTP status code returned by the endpoint on the most recent attempt, if any.
        template_error (str | Unset): The payload transform error, when the subscription's template failed to render.
            Set for both on_transform_error modes: with fail the delivery was not sent; with fallback the default envelope
            was sent instead.
        webhook_description (str | Unset): Description of that webhook. Set in delivery listings.
        webhook_url (str | Unset): URL of that webhook. Set in delivery listings.
    """

    attempt_count: int
    created_at: datetime.datetime
    delivery_id: str
    event_id: str
    max_attempts: int
    status: DeliveryItemStatus
    webhook_id: str
    schema: str | Unset = UNSET
    consumer: str | Unset = UNSET
    error_category: DeliveryItemErrorCategory | Unset = UNSET
    error_message: str | Unset = UNSET
    event_name: str | Unset = UNSET
    expires_at: datetime.datetime | Unset = UNSET
    last_attempted_at: datetime.datetime | Unset = UNSET
    next_retry_at: datetime.datetime | Unset = UNSET
    response_body: str | Unset = UNSET
    response_code: int | Unset = UNSET
    template_error: str | Unset = UNSET
    webhook_description: str | Unset = UNSET
    webhook_url: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        attempt_count = self.attempt_count

        created_at = self.created_at.isoformat()

        delivery_id = self.delivery_id

        event_id = self.event_id

        max_attempts = self.max_attempts

        status = self.status.value

        webhook_id = self.webhook_id

        schema = self.schema

        consumer = self.consumer

        error_category: str | Unset = UNSET
        if not isinstance(self.error_category, Unset):
            error_category = self.error_category.value

        error_message = self.error_message

        event_name = self.event_name

        expires_at: str | Unset = UNSET
        if not isinstance(self.expires_at, Unset):
            expires_at = self.expires_at.isoformat()

        last_attempted_at: str | Unset = UNSET
        if not isinstance(self.last_attempted_at, Unset):
            last_attempted_at = self.last_attempted_at.isoformat()

        next_retry_at: str | Unset = UNSET
        if not isinstance(self.next_retry_at, Unset):
            next_retry_at = self.next_retry_at.isoformat()

        response_body = self.response_body

        response_code = self.response_code

        template_error = self.template_error

        webhook_description = self.webhook_description

        webhook_url = self.webhook_url

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "attempt_count": attempt_count,
                "created_at": created_at,
                "delivery_id": delivery_id,
                "event_id": event_id,
                "max_attempts": max_attempts,
                "status": status,
                "webhook_id": webhook_id,
            }
        )
        if schema is not UNSET:
            field_dict["$schema"] = schema
        if consumer is not UNSET:
            field_dict["consumer"] = consumer
        if error_category is not UNSET:
            field_dict["error_category"] = error_category
        if error_message is not UNSET:
            field_dict["error_message"] = error_message
        if event_name is not UNSET:
            field_dict["event_name"] = event_name
        if expires_at is not UNSET:
            field_dict["expires_at"] = expires_at
        if last_attempted_at is not UNSET:
            field_dict["last_attempted_at"] = last_attempted_at
        if next_retry_at is not UNSET:
            field_dict["next_retry_at"] = next_retry_at
        if response_body is not UNSET:
            field_dict["response_body"] = response_body
        if response_code is not UNSET:
            field_dict["response_code"] = response_code
        if template_error is not UNSET:
            field_dict["template_error"] = template_error
        if webhook_description is not UNSET:
            field_dict["webhook_description"] = webhook_description
        if webhook_url is not UNSET:
            field_dict["webhook_url"] = webhook_url

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        attempt_count = d.pop("attempt_count")

        created_at = datetime.datetime.fromisoformat(d.pop("created_at"))

        delivery_id = d.pop("delivery_id")

        event_id = d.pop("event_id")

        max_attempts = d.pop("max_attempts")

        status = DeliveryItemStatus(d.pop("status"))

        webhook_id = d.pop("webhook_id")

        schema = d.pop("$schema", UNSET)

        consumer = d.pop("consumer", UNSET)

        _error_category = d.pop("error_category", UNSET)
        error_category: DeliveryItemErrorCategory | Unset
        if isinstance(_error_category, Unset):
            error_category = UNSET
        else:
            error_category = DeliveryItemErrorCategory(_error_category)

        error_message = d.pop("error_message", UNSET)

        event_name = d.pop("event_name", UNSET)

        _expires_at = d.pop("expires_at", UNSET)
        expires_at: datetime.datetime | Unset
        if isinstance(_expires_at, Unset):
            expires_at = UNSET
        else:
            expires_at = datetime.datetime.fromisoformat(_expires_at)

        _last_attempted_at = d.pop("last_attempted_at", UNSET)
        last_attempted_at: datetime.datetime | Unset
        if isinstance(_last_attempted_at, Unset):
            last_attempted_at = UNSET
        else:
            last_attempted_at = datetime.datetime.fromisoformat(_last_attempted_at)

        _next_retry_at = d.pop("next_retry_at", UNSET)
        next_retry_at: datetime.datetime | Unset
        if isinstance(_next_retry_at, Unset):
            next_retry_at = UNSET
        else:
            next_retry_at = datetime.datetime.fromisoformat(_next_retry_at)

        response_body = d.pop("response_body", UNSET)

        response_code = d.pop("response_code", UNSET)

        template_error = d.pop("template_error", UNSET)

        webhook_description = d.pop("webhook_description", UNSET)

        webhook_url = d.pop("webhook_url", UNSET)

        delivery_item = cls(
            attempt_count=attempt_count,
            created_at=created_at,
            delivery_id=delivery_id,
            event_id=event_id,
            max_attempts=max_attempts,
            status=status,
            webhook_id=webhook_id,
            schema=schema,
            consumer=consumer,
            error_category=error_category,
            error_message=error_message,
            event_name=event_name,
            expires_at=expires_at,
            last_attempted_at=last_attempted_at,
            next_retry_at=next_retry_at,
            response_body=response_body,
            response_code=response_code,
            template_error=template_error,
            webhook_description=webhook_description,
            webhook_url=webhook_url,
        )

        return delivery_item
