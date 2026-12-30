from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RepushBatchInputBody")


@_attrs_define
class RepushBatchInputBody:
    """
    Attributes:
        repush_id (str): repush_id returned by an earlier GET .../events?prepare_repush=true call.
        schema (str | Unset): A URL to the JSON Schema for this object.
        ttl_seconds (int | Unset): Gives every copy a new time-to-live in seconds, counted from the re-push; 0 means no
            expiry. Omitted, each copy keeps its original's deadline, and an occurrence past it is skipped and counted as
            failed.
    """

    repush_id: str
    schema: str | Unset = UNSET
    ttl_seconds: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        repush_id = self.repush_id

        schema = self.schema

        ttl_seconds = self.ttl_seconds

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "repush_id": repush_id,
            }
        )
        if schema is not UNSET:
            field_dict["$schema"] = schema
        if ttl_seconds is not UNSET:
            field_dict["ttl_seconds"] = ttl_seconds

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        repush_id = d.pop("repush_id")

        schema = d.pop("$schema", UNSET)

        ttl_seconds = d.pop("ttl_seconds", UNSET)

        repush_batch_input_body = cls(
            repush_id=repush_id,
            schema=schema,
            ttl_seconds=ttl_seconds,
        )

        return repush_batch_input_body
