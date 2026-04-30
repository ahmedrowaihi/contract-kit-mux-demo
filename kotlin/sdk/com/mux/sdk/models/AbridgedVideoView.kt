package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AbridgedVideoView(
    public val id: String,
    @SerialName("viewer_os_family") public val viewerOsFamily: String,
    @SerialName("viewer_application_name") public val viewerApplicationName: String,
    @SerialName("video_title") public val videoTitle: String,
    @SerialName("total_row_count") public val totalRowCount: Long,
    @SerialName("player_error_message") public val playerErrorMessage: String,
    @SerialName("player_error_code") public val playerErrorCode: String,
    @SerialName("error_type_id") public val errorTypeId: Int,
    @SerialName("country_code") public val countryCode: String,
    @SerialName("view_start") public val viewStart: String,
    @SerialName("view_end") public val viewEnd: String,
    @SerialName("viewer_experience_score") public val viewerExperienceScore: Float,
    @SerialName("watch_time") public val watchTime: Int,
    @SerialName("playback_failure") public val playbackFailure: Boolean,
)
