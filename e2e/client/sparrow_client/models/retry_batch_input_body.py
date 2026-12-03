from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RetryBatchInputBody")


@_attrs_define
class RetryBatchInputBody:
    """
    Attributes:
        retry_id (str): retry_id returned by an earlier GET .../deliveries?prepare_retry=true call.
        schema (str | Unset): A URL to the JSON Schema for this object.
        respect_ttl (bool | Unset): true keeps the expiry each delivery got from its event's ttl_seconds or expires_at:
            a delivery whose expiry has passed fails as expired instead of being sent (it still counts as queued), and the
            new attempts stop at the expiry. false (default) retries without expiry. Use it to send what a pause held
            without sending events that are no longer wanted.
    """

    retry_id: str
    schema: str | Unset = UNSET
    respect_ttl: bool | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        retry_id = self.retry_id

        schema = self.schema

        respect_ttl = self.respect_ttl

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "retry_id": retry_id,
            }
        )
        if schema is not UNSET:
            field_dict["$schema"] = schema
        if respect_ttl is not UNSET:
            field_dict["respect_ttl"] = respect_ttl

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        retry_id = d.pop("retry_id")

        schema = d.pop("$schema", UNSET)

        respect_ttl = d.pop("respect_ttl", UNSET)

        retry_batch_input_body = cls(
            retry_id=retry_id,
            schema=schema,
            respect_ttl=respect_ttl,
        )

        return retry_batch_input_body
