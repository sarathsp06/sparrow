from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RepushEventOptions")


@_attrs_define
class RepushEventOptions:
    """
    Attributes:
        schema (str | Unset): A URL to the JSON Schema for this object.
        ttl_seconds (int | Unset): Gives the copy a new time-to-live in seconds, counted from the re-push; 0 means no
            expiry. Omitted, the copy keeps the original's deadline, and an occurrence past it is refused with 409.
    """

    schema: str | Unset = UNSET
    ttl_seconds: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        schema = self.schema

        ttl_seconds = self.ttl_seconds

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if schema is not UNSET:
            field_dict["$schema"] = schema
        if ttl_seconds is not UNSET:
            field_dict["ttl_seconds"] = ttl_seconds

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        schema = d.pop("$schema", UNSET)

        ttl_seconds = d.pop("ttl_seconds", UNSET)

        repush_event_options = cls(
            schema=schema,
            ttl_seconds=ttl_seconds,
        )

        return repush_event_options
