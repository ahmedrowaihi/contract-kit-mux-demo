package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/filters */
public suspend fun FiltersApi.listFilters(): ListFiltersResponse {
    return this.listFilters(options = RequestOptions())
}

/** GET /data/v1/filters */
public suspend fun FiltersApi.listFiltersWithResponse(): Pair<ListFiltersResponse, Response> {
    return this.listFiltersWithResponse(options = RequestOptions())
}

/** GET /data/v1/filters/{FILTER_ID} */
public suspend fun FiltersApi.listFilterValues(
    FILTERID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    timeframe]: List<String>?
): ListFilterValuesResponse {
    return this.listFilterValues(FILTERID = FILTERID, limit = limit, page = page, filters] = filters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/filters/{FILTER_ID} */
public suspend fun FiltersApi.listFilterValuesWithResponse(
    FILTERID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    timeframe]: List<String>?
): Pair<ListFilterValuesResponse, Response> {
    return this.listFilterValuesWithResponse(FILTERID = FILTERID, limit = limit, page = page, filters] = filters], timeframe] = timeframe], options = RequestOptions())
}
