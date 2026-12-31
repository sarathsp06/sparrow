from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.ai_drafting_struct import AIDraftingStruct
    from ..models.alert_delivery_struct import AlertDeliveryStruct
    from ..models.portal_struct import PortalStruct


T = TypeVar("T", bound="CapabilitiesOutputBody")


@_attrs_define
class CapabilitiesOutputBody:
    """
    Attributes:
        ai_drafting (AIDraftingStruct):
        alert_delivery (AlertDeliveryStruct):
        portal (PortalStruct):
        version (str): Sparrow server version, as the build embedded it (bare semver such as 1.4.0; builds without
            ldflags report -NOVERSION-). Also in GET /health.
        schema (str | Unset): A URL to the JSON Schema for this object.
    """

    ai_drafting: AIDraftingStruct
    alert_delivery: AlertDeliveryStruct
    portal: PortalStruct
    version: str
    schema: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        ai_drafting = self.ai_drafting.to_dict()

        alert_delivery = self.alert_delivery.to_dict()

        portal = self.portal.to_dict()

        version = self.version

        schema = self.schema

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "ai_drafting": ai_drafting,
                "alert_delivery": alert_delivery,
                "portal": portal,
                "version": version,
            }
        )
        if schema is not UNSET:
            field_dict["$schema"] = schema

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.ai_drafting_struct import AIDraftingStruct  # noqa: PLC0415
        from ..models.alert_delivery_struct import AlertDeliveryStruct  # noqa: PLC0415
        from ..models.portal_struct import PortalStruct  # noqa: PLC0415

        d = dict(src_dict)
        ai_drafting = AIDraftingStruct.from_dict(d.pop("ai_drafting"))

        alert_delivery = AlertDeliveryStruct.from_dict(d.pop("alert_delivery"))

        portal = PortalStruct.from_dict(d.pop("portal"))

        version = d.pop("version")

        schema = d.pop("$schema", UNSET)

        capabilities_output_body = cls(
            ai_drafting=ai_drafting,
            alert_delivery=alert_delivery,
            portal=portal,
            version=version,
            schema=schema,
        )

        return capabilities_output_body
