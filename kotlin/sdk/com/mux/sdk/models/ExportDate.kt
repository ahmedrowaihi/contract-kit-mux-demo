package com.mux.sdk.models

import kotlinx.datetime.LocalDate
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ExportDate(
    @SerialName("export_date") public val exportDate: LocalDate,
    public val files: List<ExportFile>,
)
