package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
public suspend fun ThumbnailsApi.getThumbnail(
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
    latest: Boolean?
): ByteArray {
    return this.getThumbnail(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, time = time, width = width, height = height, rotate = rotate, fitMode = fitMode, flipV = flipV, flipH = flipH, programTime = programTime, latest = latest, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
public suspend fun ThumbnailsApi.getThumbnailWithResponse(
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
    latest: Boolean?
): Pair<ByteArray, Response> {
    return this.getThumbnailWithResponse(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, time = time, width = width, height = height, rotate = rotate, fitMode = fitMode, flipV = flipV, flipH = flipH, programTime = programTime, latest = latest, options = RequestOptions())
}
