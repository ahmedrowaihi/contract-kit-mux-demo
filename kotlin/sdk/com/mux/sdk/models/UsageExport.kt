package com.mux.sdk.models

import kotlinx.datetime.LocalDate
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UsageExport(
    public val date: LocalDate,
    @SerialName("file_size") public val fileSize: Int,
    @SerialName("download_url") public val downloadUrl: String,
    @SerialName("download_url_expires_at") public val downloadUrlExpiresAt: Int,
)
