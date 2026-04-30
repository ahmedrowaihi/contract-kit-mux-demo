package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface ThumbnailsApi {
    /** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
    suspend fun getThumbnail(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Boolean?,
        flipH: Boolean?,
        programTime: Int?,
        latest: Boolean?,
        options: RequestOptions
    ): ByteArray

    /** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
    suspend fun getThumbnailWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Boolean?,
        flipH: Boolean?,
        programTime: Int?,
        latest: Boolean?,
        options: RequestOptions
    ): Pair<ByteArray, Response>
}
