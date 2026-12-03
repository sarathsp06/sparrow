from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.push_event_body_labels import PushEventBodyLabels
    from ..models.push_event_body_metadata import PushEventBodyMetadata
    from ..models.push_event_body_payload import PushEventBodyPayload


T = TypeVar("T", bound="PushEventBody")


@_attrs_define
class PushEventBody:
    """
    Attributes:
        payload (PushEventBodyPayload): Event payload, a JSON object. Validated softly against the event type's JSON
            Schema if one is registered. The whole request body is limited to 1 MiB (413 above that).
        schema (str | Unset): A URL to the JSON Schema for this object.
        expires_at (datetime.datetime | Unset): RFC 3339 deadline for delivering the occurrence. A delivery attempt that
            would start after it is not made and the delivery fails as expired. Unlike ttl_seconds it is fixed at push, so a
            fan-out that runs late (after an outage, a restart or a backed-up queue) cannot extend it. Must be in the future
            and after scheduled_at; not allowed with ttl_seconds (400). Manual retries ignore it unless they set
            respect_ttl; a re-push of the occurrence has no expiry.
        idempotency_key (str | Unset): Client-supplied deduplication key, unique per consumer. A push whose key matches
            an earlier event in the same consumer still returns 201, with duplicate: true and the original event_id, and
            creates no event or deliveries. The key is kept as long as the event (see SPARROW_EVENT_RETENTION_DAYS).
        labels (PushEventBodyLabels | Unset): Key/value labels a subscription's label_filters match against to decide
            which subscriptions receive this occurrence. At most 20 pairs; keys up to 64 characters of letters, digits, '.',
            '_' and '-'; values up to 256 characters.
        metadata (PushEventBodyMetadata | Unset): Arbitrary key/value metadata stored with the occurrence.
        scheduled_at (datetime.datetime | Unset): RFC 3339 time to deliver the event at. Omitted or in the past means
            immediate. The event is stored right away but fans out to subscriptions only at this time; ttl_seconds counts
            from then. At most one year ahead (400 beyond that). Replays of a scheduled occurrence are immediate.
        ttl_seconds (int | Unset): Time-to-live in seconds, counted from fan-out. A delivery attempt that would start
            after it expires is not made and the delivery fails as expired. 0 or omitted means no expiry. Manual retries
            ignore it unless they set respect_ttl. For a deadline that a late fan-out cannot extend, use expires_at instead.
    """

    payload: PushEventBodyPayload
    schema: str | Unset = UNSET
    expires_at: datetime.datetime | Unset = UNSET
    idempotency_key: str | Unset = UNSET
    labels: PushEventBodyLabels | Unset = UNSET
    metadata: PushEventBodyMetadata | Unset = UNSET
    scheduled_at: datetime.datetime | Unset = UNSET
    ttl_seconds: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        payload = self.payload.to_dict()

        schema = self.schema

        expires_at: str | Unset = UNSET
        if not isinstance(self.expires_at, Unset):
            expires_at = self.expires_at.isoformat()

        idempotency_key = self.idempotency_key

        labels: dict[str, Any] | Unset = UNSET
        if not isinstance(self.labels, Unset):
            labels = self.labels.to_dict()

        metadata: dict[str, Any] | Unset = UNSET
        if not isinstance(self.metadata, Unset):
            metadata = self.metadata.to_dict()

        scheduled_at: str | Unset = UNSET
        if not isinstance(self.scheduled_at, Unset):
            scheduled_at = self.scheduled_at.isoformat()

        ttl_seconds = self.ttl_seconds

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "payload": payload,
            }
        )
        if schema is not UNSET:
            field_dict["$schema"] = schema
        if expires_at is not UNSET:
            field_dict["expires_at"] = expires_at
        if idempotency_key is not UNSET:
            field_dict["idempotency_key"] = idempotency_key
        if labels is not UNSET:
            field_dict["labels"] = labels
        if metadata is not UNSET:
            field_dict["metadata"] = metadata
        if scheduled_at is not UNSET:
            field_dict["scheduled_at"] = scheduled_at
        if ttl_seconds is not UNSET:
            field_dict["ttl_seconds"] = ttl_seconds

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.push_event_body_labels import PushEventBodyLabels  # noqa: PLC0415
        from ..models.push_event_body_metadata import PushEventBodyMetadata  # noqa: PLC0415
        from ..models.push_event_body_payload import PushEventBodyPayload  # noqa: PLC0415

        d = dict(src_dict)
        payload = PushEventBodyPayload.from_dict(d.pop("payload"))

        schema = d.pop("$schema", UNSET)

        _expires_at = d.pop("expires_at", UNSET)
        expires_at: datetime.datetime | Unset
        if isinstance(_expires_at, Unset):
            expires_at = UNSET
        else:
            expires_at = datetime.datetime.fromisoformat(_expires_at)

        idempotency_key = d.pop("idempotency_key", UNSET)

        _labels = d.pop("labels", UNSET)
        labels: PushEventBodyLabels | Unset
        if isinstance(_labels, Unset):
            labels = UNSET
        else:
            labels = PushEventBodyLabels.from_dict(_labels)

        _metadata = d.pop("metadata", UNSET)
        metadata: PushEventBodyMetadata | Unset
        if isinstance(_metadata, Unset):
            metadata = UNSET
        else:
            metadata = PushEventBodyMetadata.from_dict(_metadata)

        _scheduled_at = d.pop("scheduled_at", UNSET)
        scheduled_at: datetime.datetime | Unset
        if isinstance(_scheduled_at, Unset):
            scheduled_at = UNSET
        else:
            scheduled_at = datetime.datetime.fromisoformat(_scheduled_at)

        ttl_seconds = d.pop("ttl_seconds", UNSET)

        push_event_body = cls(
            payload=payload,
            schema=schema,
            expires_at=expires_at,
            idempotency_key=idempotency_key,
            labels=labels,
            metadata=metadata,
            scheduled_at=scheduled_at,
            ttl_seconds=ttl_seconds,
        )

        return push_event_body
