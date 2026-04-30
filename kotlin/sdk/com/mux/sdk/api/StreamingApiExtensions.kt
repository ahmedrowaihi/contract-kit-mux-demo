package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /{PLAYBACK_ID}.m3u8 */
public suspend fun StreamingApi.getHlsManifest(
    PLAYBACKID: String,
    TOKEN: String?,
    redundantStreams: Boolean?,
    rokuTrickPlay: Boolean?,
    defaultSubtitlesLang: String?,
    maxResolution: GetHlsManifest_Param_MaxResolution?,
    minResolution: GetHlsManifest_Param_MinResolution?,
    renditionOrder: GetHlsManifest_Param_RenditionOrder?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?,
    excludePdt: Boolean?
): String {
    return this.getHlsManifest(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, redundantStreams = redundantStreams, rokuTrickPlay = rokuTrickPlay, defaultSubtitlesLang = defaultSubtitlesLang, maxResolution = maxResolution, minResolution = minResolution, renditionOrder = renditionOrder, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, excludePdt = excludePdt, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}.m3u8 */
public suspend fun StreamingApi.getHlsManifestWithResponse(
    PLAYBACKID: String,
    TOKEN: String?,
    redundantStreams: Boolean?,
    rokuTrickPlay: Boolean?,
    defaultSubtitlesLang: String?,
    maxResolution: GetHlsManifest_Param_MaxResolution?,
    minResolution: GetHlsManifest_Param_MinResolution?,
    renditionOrder: GetHlsManifest_Param_RenditionOrder?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?,
    excludePdt: Boolean?
): Pair<String, Response> {
    return this.getHlsManifestWithResponse(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, redundantStreams = redundantStreams, rokuTrickPlay = rokuTrickPlay, defaultSubtitlesLang = defaultSubtitlesLang, maxResolution = maxResolution, minResolution = minResolution, renditionOrder = renditionOrder, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, excludePdt = excludePdt, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/{FILENAME} */
public suspend fun StreamingApi.getStaticRendition(
    PLAYBACKID: String,
    FILENAME: GetStaticRendition_Param_FILENAME,
    TOKEN: String?
): ByteArray {
    return this.getStaticRendition(PLAYBACKID = PLAYBACKID, FILENAME = FILENAME, TOKEN = TOKEN, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/{FILENAME} */
public suspend fun StreamingApi.getStaticRenditionWithResponse(
    PLAYBACKID: String,
    FILENAME: GetStaticRendition_Param_FILENAME,
    TOKEN: String?
): Pair<ByteArray, Response> {
    return this.getStaticRenditionWithResponse(PLAYBACKID = PLAYBACKID, FILENAME = FILENAME, TOKEN = TOKEN, options = RequestOptions())
}
