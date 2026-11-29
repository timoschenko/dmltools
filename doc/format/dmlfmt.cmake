# SPDX-License-Identifier: GPL-2.0-only
# Copyright (C) 2026 Sergei Timoshchenko

include_guard(GLOBAL)

if(CMAKE_VERSION VERSION_LESS "3.22")
  message(FATAL_ERROR "dmlfmt.cmake requires CMake 3.22 or newer")
endif()

find_program(DMLFMT_EXECUTABLE
  NAMES dmlfmt
  DOC "Path to the dmlfmt DML code formatter executable"
)

option(DMLFMT_REQUIRED
  "Fail CMake configuration if dmlfmt executable is not found"
  OFF
)

set(DMLFMT_DEFAULT_FLAGS "" CACHE STRING
  "Semicolon-separated default flags passed to every dmlfmt invocation"
)

option(DMLFMT_FOLLOW_ALL_IMPORT
  "Pass --follow-all-import to dmlfmt by default"
  OFF
)

option(DMLFMT_EXCLUDE_SIMICS_PACKAGES
  "Exclude Simics packages and build dir via --extend-exclude"
  ON
)

set(DMLFMT_ALL_TARGET "dmlfmt" CACHE STRING
  "Name of the aggregate target that formats all registered DML modules"
)

set(DMLFMT_CHECK_ALL_TARGET "dmlfmt-check" CACHE STRING
  "Aggregate target that checks formatting of registered DML modules"
)

define_property(GLOBAL PROPERTY _DMLFMT_REGISTERED_MODULES
  BRIEF_DOCS "Simics modules registered with dmlfmt_add_target"
  FULL_DOCS  "Simics modules registered with dmlfmt_add_target"
)

function(_dmlfmt_check_executable out_ok)
  if(DMLFMT_EXECUTABLE AND EXISTS "${DMLFMT_EXECUTABLE}")
    set(${out_ok} TRUE PARENT_SCOPE)
    return()
  endif()

  if(DMLFMT_REQUIRED)
    message(FATAL_ERROR
      "dmlfmt executable not found (DMLFMT_REQUIRED=ON). "
      "Install dmlfmt into PATH or pass -DDMLFMT_EXECUTABLE=/path/to/dmlfmt."
    )
  endif()

  get_property(_warned GLOBAL PROPERTY _DMLFMT_MISSING_WARNED)
  if(NOT _warned)
    set_property(GLOBAL PROPERTY _DMLFMT_MISSING_WARNED TRUE)
    message(WARNING
      "dmlfmt executable not found; formatting targets will not be created. "
      "Install dmlfmt into PATH or pass -DDMLFMT_EXECUTABLE=/path/to/dmlfmt."
    )
  endif()
  set(${out_ok} FALSE PARENT_SCOPE)
endfunction()

function(_dmlfmt_regex_escape input out_var)
  string(REPLACE "\\" "/" _escaped "${input}")
  if(NOT "${_escaped}" STREQUAL "/")
    string(REGEX REPLACE "/+$" "" _escaped "${_escaped}")
  endif()
  foreach(_ch IN ITEMS "." "+" "*" "?" "^" "$" "(" ")" "[" "]" "{" "}" "|")
    string(REPLACE "${_ch}" "\\${_ch}" _escaped "${_escaped}")
  endforeach()
  set(${out_var} "${_escaped}" PARENT_SCOPE)
endfunction()

function(_dmlfmt_format_prefix_regex norm_path out_regex_var)
  string(REPLACE "\\" "/" _p "${norm_path}")
  if(_p MATCHES "^([A-Za-z]):(.*)$")
    set(_drive "${CMAKE_MATCH_1}")
    set(_rest "${CMAKE_MATCH_2}")
    string(REGEX REPLACE "^/+" "" _rest "${_rest}")
    string(REGEX REPLACE "/+$" "" _rest "${_rest}")
    if(NOT _rest)
      set(${out_regex_var} "" PARENT_SCOPE)
      return()
    endif()
    _dmlfmt_regex_escape("${_rest}" _esc_rest)
    set(${out_regex_var}
      "^/(?:(?i:${_drive}):/)?${_esc_rest}/"
      PARENT_SCOPE
    )
    return()
  endif()
  string(REGEX REPLACE "^/+" "/" _p "${_p}")
  if("${_p}" STREQUAL "/")
    set(${out_regex_var} "" PARENT_SCOPE)
    return()
  endif()
  _dmlfmt_regex_escape("${_p}" _esc)
  if(_esc)
    set(${out_regex_var} "^${_esc}/" PARENT_SCOPE)
  else()
    set(${out_regex_var} "" PARENT_SCOPE)
  endif()
endfunction()

function(_dmlfmt_append_prefix_regex path out_list_var)
  if(NOT path)
    return()
  endif()
  set(_list "${${out_list_var}}")
  cmake_path(NORMAL_PATH path OUTPUT_VARIABLE _norm)
  _dmlfmt_format_prefix_regex("${_norm}" _rx_norm)
  if(_rx_norm)
    list(APPEND _list "${_rx_norm}")
  endif()
  if(EXISTS "${_norm}")
    file(REAL_PATH "${_norm}" _real)
    cmake_path(NORMAL_PATH _real OUTPUT_VARIABLE _real_norm)
    if(NOT "${_real_norm}" STREQUAL "${_norm}")
      _dmlfmt_format_prefix_regex("${_real_norm}" _rx_real)
      if(_rx_real)
        list(APPEND _list "${_rx_real}")
      endif()
    endif()
  endif()
  set(${out_list_var} "${_list}" PARENT_SCOPE)
endfunction()

function(_dmlfmt_find_vcs_root start_dir out_root_var)
  set(_cur "${start_dir}")
  if(NOT IS_DIRECTORY "${_cur}")
    cmake_path(GET _cur PARENT_PATH _cur)
  endif()
  set(_depth 0)
  while(_cur AND _depth LESS 64)
    if(EXISTS "${_cur}/.git" OR EXISTS "${_cur}/.hg")
      set(${out_root_var} "${_cur}" PARENT_SCOPE)
      return()
    endif()
    cmake_path(GET _cur PARENT_PATH _parent)
    if("${_parent}" STREQUAL "${_cur}")
      break()
    endif()
    set(_cur "${_parent}")
    math(EXPR _depth "${_depth} + 1")
  endwhile()
  set(${out_root_var} "" PARENT_SCOPE)
endfunction()

function(_dmlfmt_append_rel_prefix_if_under root_dir target_dir out_list_var)
  if(NOT root_dir OR NOT target_dir)
    return()
  endif()
  cmake_path(NORMAL_PATH root_dir OUTPUT_VARIABLE _root_norm)
  cmake_path(NORMAL_PATH target_dir OUTPUT_VARIABLE _target_norm)
  if("${_root_norm}" STREQUAL "${_target_norm}")
    return()
  endif()
  cmake_path(IS_PREFIX _root_norm "${_target_norm}" NORMALIZE _is_under)
  if(NOT _is_under)
    return()
  endif()
  cmake_path(RELATIVE_PATH _target_norm
    BASE_DIRECTORY "${_root_norm}"
    OUTPUT_VARIABLE _rel
  )
  if(NOT _rel OR "${_rel}" STREQUAL ".")
    return()
  endif()
  _dmlfmt_regex_escape("${_rel}" _esc_rel)
  if(_esc_rel)
    set(_list "${${out_list_var}}")
    list(APPEND _list "^/${_esc_rel}/")
    set(${out_list_var} "${_list}" PARENT_SCOPE)
  endif()
endfunction()

function(_dmlfmt_build_default_excludes source_dirs out_list_var)
  set(_patterns "")

  if(DEFINED SIMICS_BASE_DIR AND SIMICS_BASE_DIR)
    _dmlfmt_append_prefix_regex("${SIMICS_BASE_DIR}" _patterns)
  endif()

  if(DEFINED PACKAGE_LIST_PKGS AND PACKAGE_LIST_PKGS)
    foreach(_pkg IN LISTS PACKAGE_LIST_PKGS)
      _dmlfmt_append_prefix_regex("${_pkg}" _patterns)
    endforeach()
  endif()

  if(CMAKE_BINARY_DIR)
    _dmlfmt_append_prefix_regex("${CMAKE_BINARY_DIR}" _patterns)
    if(EXISTS "${CMAKE_BINARY_DIR}")
      file(REAL_PATH "${CMAKE_BINARY_DIR}" _bin_real)
    else()
      set(_bin_real "${CMAKE_BINARY_DIR}")
    endif()
    foreach(_src_dir IN LISTS source_dirs)
      _dmlfmt_find_vcs_root("${_src_dir}" _vcs_root)
      if(_vcs_root)
        _dmlfmt_append_rel_prefix_if_under(
          "${_vcs_root}" "${_bin_real}" _patterns
        )
      endif()
    endforeach()
  endif()

  if(_patterns)
    list(REMOVE_DUPLICATES _patterns)
  endif()
  set(${out_list_var} "${_patterns}" PARENT_SCOPE)
endfunction()

function(_dmlfmt_is_package_dir dir out_var)
  cmake_path(NORMAL_PATH dir OUTPUT_VARIABLE _dir_norm)
  set(_dir_candidates "${_dir_norm}")
  if(EXISTS "${_dir_norm}")
    file(REAL_PATH "${_dir_norm}" _dir_real)
    cmake_path(NORMAL_PATH _dir_real OUTPUT_VARIABLE _dir_real_norm)
    if(NOT "${_dir_real_norm}" STREQUAL "${_dir_norm}")
      list(APPEND _dir_candidates "${_dir_real_norm}")
    endif()
  endif()

  set(_pkg_roots "")
  if(DEFINED SIMICS_BASE_DIR AND SIMICS_BASE_DIR)
    list(APPEND _pkg_roots "${SIMICS_BASE_DIR}")
  endif()
  if(DEFINED PACKAGE_LIST_PKGS AND PACKAGE_LIST_PKGS)
    list(APPEND _pkg_roots ${PACKAGE_LIST_PKGS})
  endif()

  foreach(_pkg IN LISTS _pkg_roots)
    if(NOT _pkg)
      continue()
    endif()
    cmake_path(NORMAL_PATH _pkg OUTPUT_VARIABLE _pkg_norm)
    set(_pkg_candidates "${_pkg_norm}")
    if(EXISTS "${_pkg_norm}")
      file(REAL_PATH "${_pkg_norm}" _pkg_real)
      cmake_path(NORMAL_PATH _pkg_real OUTPUT_VARIABLE _pkg_real_norm)
      if(NOT "${_pkg_real_norm}" STREQUAL "${_pkg_norm}")
        list(APPEND _pkg_candidates "${_pkg_real_norm}")
      endif()
    endif()
    foreach(_d IN LISTS _dir_candidates)
      foreach(_p IN LISTS _pkg_candidates)
        cmake_path(IS_PREFIX _p "${_d}" NORMALIZE _is_under)
        if(_is_under)
          set(${out_var} TRUE PARENT_SCOPE)
          return()
        endif()
      endforeach()
    endforeach()
  endforeach()

  set(${out_var} FALSE PARENT_SCOPE)
endfunction()

function(_dmlfmt_ensure_aggregate_targets)
  if(DMLFMT_ALL_TARGET AND NOT TARGET "${DMLFMT_ALL_TARGET}")
    add_custom_target("${DMLFMT_ALL_TARGET}"
      COMMENT "Formatting all registered Simics DML modules"
    )
  endif()

  if(DMLFMT_CHECK_ALL_TARGET AND NOT TARGET "${DMLFMT_CHECK_ALL_TARGET}")
    add_custom_target("${DMLFMT_CHECK_ALL_TARGET}"
      COMMENT "Checking formatting of all registered Simics DML modules"
    )
  endif()

  if(DMLFMT_ALL_TARGET AND TARGET "${DMLFMT_ALL_TARGET}"
      AND NOT TARGET list-dmlfmt-targets)
    add_custom_target(list-dmlfmt-targets
      COMMAND "${CMAKE_COMMAND}" -E echo
        "$<TARGET_PROPERTY:${DMLFMT_ALL_TARGET},MANUALLY_ADDED_DEPENDENCIES>"
      COMMENT "Listing registered dmlfmt targets"
      COMMAND_EXPAND_LISTS
      VERBATIM
    )
  endif()
endfunction()

macro(_dmlfmt_parse_args start_idx fn_argc prefix opts ones multis)
  cmake_policy(PUSH)
  if(POLICY CMP0174)
    cmake_policy(SET CMP0174 NEW)
  endif()
  cmake_parse_arguments(PARSE_ARGV ${start_idx} ${prefix}
    "${opts}" "${ones}" "${multis}"
  )
  cmake_policy(POP)
  if(NOT POLICY CMP0174 AND ${fn_argc} GREATER ${start_idx})
    set(_dmlfmt_pa_opts "${opts}")
    set(_dmlfmt_pa_ones "${ones}")
    set(_dmlfmt_pa_multis "${multis}")
    set(_dmlfmt_pa_expect "")
    math(EXPR _dmlfmt_pa_last "${fn_argc} - 1")
    foreach(_dmlfmt_pa_i RANGE ${start_idx} ${_dmlfmt_pa_last})
      set(_dmlfmt_pa_arg "${ARGV${_dmlfmt_pa_i}}")
      if(_dmlfmt_pa_expect)
        if("${_dmlfmt_pa_arg}" STREQUAL "")
          set(${prefix}_${_dmlfmt_pa_expect} "")
        endif()
        set(_dmlfmt_pa_expect "")
      elseif(_dmlfmt_pa_arg IN_LIST _dmlfmt_pa_ones)
        set(_dmlfmt_pa_expect "${_dmlfmt_pa_arg}")
      elseif(_dmlfmt_pa_arg IN_LIST _dmlfmt_pa_opts
          OR _dmlfmt_pa_arg IN_LIST _dmlfmt_pa_multis)
        set(_dmlfmt_pa_expect "")
      endif()
    endforeach()
  endif()
endmacro()

function(dmlfmt_add_target module)
  set(_options
    NO_CHECK_TARGET
    NO_AGGREGATE
    FOLLOW_ALL_IMPORT
    NO_DEFAULT_SIMICS_EXCLUDE
  )
  set(_one_value_args
    TARGET_NAME
    CHECK_TARGET_NAME
    PREFIX
    CHECK_PREFIX
    LINE_LENGTH
    INCLUDE_EXTERNAL
    EXCLUDE
    EXTEND_EXCLUDE
    FORCE_EXCLUDE
  )
  set(_multi_value_args
    EXTRA_FLAGS
    EXTRA_DMLC_FLAGS
    DML_SOURCES
  )
  _dmlfmt_parse_args(1 "${ARGC}" ARG
    "${_options}" "${_one_value_args}" "${_multi_value_args}"
  )

  if(ARG_UNPARSED_ARGUMENTS)
    string(REPLACE ";" " " _unparsed "${ARG_UNPARSED_ARGUMENTS}")
    message(FATAL_ERROR
      "dmlfmt_add_target(${module}): unexpected arguments: ${_unparsed}"
    )
  endif()

  if(ARG_KEYWORDS_MISSING_VALUES)
    string(REPLACE ";" " " _missing "${ARG_KEYWORDS_MISSING_VALUES}")
    message(FATAL_ERROR
      "dmlfmt_add_target(${module}): missing values for: ${_missing}"
    )
  endif()

  _dmlfmt_check_executable(_have_dmlfmt)
  if(NOT _have_dmlfmt)
    return()
  endif()

  if(NOT TARGET "${module}")
    message(FATAL_ERROR "dmlfmt_add_target: target '${module}' does not exist")
  endif()

  if(ARG_DML_SOURCES)
    set(_dml_sources "${ARG_DML_SOURCES}")
  else()
    get_target_property(_dml_sources "${module}" SIMICS_DML_SOURCES)
  endif()

  if(NOT _dml_sources)
    message(VERBOSE
      "dmlfmt: module '${module}' has no SIMICS_DML_SOURCES; skipping"
    )
    return()
  endif()

  get_target_property(_source_dir "${module}" SOURCE_DIR)
  if(NOT _source_dir)
    set(_source_dir "${CMAKE_CURRENT_SOURCE_DIR}")
  endif()

  set(_resolved_dml_files "")
  set(_resolved_orig_cands "")
  set(_resolved_src_dirs "")
  foreach(_src IN LISTS _dml_sources)
    if(IS_ABSOLUTE "${_src}")
      set(_cand "${_src}")
    else()
      set(_cand "${_source_dir}/${_src}")
    endif()
    if(NOT EXISTS "${_cand}")
      message(VERBOSE
        "dmlfmt: skipping missing or generated DML source '${_src}' "
        "in module '${module}'"
      )
      continue()
    endif()
    file(REAL_PATH "${_cand}" _dml_real)
    cmake_path(GET _dml_real PARENT_PATH _dml_real_dir)
    list(APPEND _resolved_dml_files "${_dml_real}")
    list(APPEND _resolved_orig_cands "${_cand}")
    list(APPEND _resolved_src_dirs "${_dml_real_dir}")
  endforeach()

  if(NOT _resolved_dml_files)
    message(VERBOSE
      "dmlfmt: no existing DML source files for module '${module}'; skipping"
    )
    return()
  endif()

  if(DEFINED ARG_PREFIX)
    set(_prefix "${ARG_PREFIX}")
  else()
    set(_prefix "dmlfmt-")
  endif()

  if(DEFINED ARG_CHECK_PREFIX)
    set(_check_prefix "${ARG_CHECK_PREFIX}")
  else()
    set(_check_prefix "dmlfmt-check-")
  endif()

  if(ARG_TARGET_NAME)
    set(_target_name "${ARG_TARGET_NAME}")
  else()
    set(_target_name "${_prefix}${module}")
  endif()

  if(ARG_CHECK_TARGET_NAME)
    set(_check_target_name "${ARG_CHECK_TARGET_NAME}")
  elseif(ARG_TARGET_NAME)
    set(_check_target_name "${ARG_TARGET_NAME}-check")
  else()
    set(_check_target_name "${_check_prefix}${module}")
  endif()

  if(TARGET "${_target_name}")
    message(FATAL_ERROR
      "dmlfmt_add_target: formatting target '${_target_name}' already exists "
      "(use TARGET_NAME to override or EXCLUDE_MODULES in "
      "dmlfmt_add_project_targets)"
    )
  endif()

  if(NOT ARG_NO_CHECK_TARGET AND TARGET "${_check_target_name}")
    message(FATAL_ERROR
      "dmlfmt_add_target: check target '${_check_target_name}' already exists "
      "(use CHECK_TARGET_NAME to override or NO_CHECK_TARGET)"
    )
  endif()

  set(_dmlfmt_flags "")
  if(DMLFMT_DEFAULT_FLAGS)
    list(APPEND _dmlfmt_flags ${DMLFMT_DEFAULT_FLAGS})
  endif()

  if(ARG_LINE_LENGTH)
    list(APPEND _dmlfmt_flags --line-length "${ARG_LINE_LENGTH}")
  endif()

  if(ARG_FOLLOW_ALL_IMPORT OR DMLFMT_FOLLOW_ALL_IMPORT)
    list(APPEND _dmlfmt_flags --follow-all-import)
  endif()

  if(ARG_INCLUDE_EXTERNAL)
    list(APPEND _dmlfmt_flags --include "${ARG_INCLUDE_EXTERNAL}")
  endif()

  if(DEFINED ARG_EXCLUDE)
    list(APPEND _dmlfmt_flags "--exclude=${ARG_EXCLUDE}")
  endif()

  if(ARG_FORCE_EXCLUDE)
    list(APPEND _dmlfmt_flags --force-exclude "${ARG_FORCE_EXCLUDE}")
  endif()

  # Merge default Simics/build-dir exclusions with user EXTEND_EXCLUDE into one
  # --extend-exclude flag because dmlfmt uses last-flag-wins parsing.
  set(_extend_parts "")
  if(DMLFMT_EXCLUDE_SIMICS_PACKAGES AND NOT ARG_NO_DEFAULT_SIMICS_EXCLUDE)
    _dmlfmt_build_default_excludes("${_resolved_src_dirs}" _extend_parts)
  endif()
  if(ARG_EXTEND_EXCLUDE)
    list(APPEND _extend_parts "(?:${ARG_EXTEND_EXCLUDE})")
  endif()
  if(_extend_parts)
    string(JOIN "|" _extend_regex ${_extend_parts})
    list(APPEND _dmlfmt_flags --extend-exclude "${_extend_regex}")
  endif()

  if(ARG_EXTRA_FLAGS)
    list(APPEND _dmlfmt_flags ${ARG_EXTRA_FLAGS})
  endif()

  # Use $<SEMICOLON> inside JOIN so list(APPEND ...) does not split the
  # generator expression when assembling multi-command targets.
  set(_raw_includes "$<TARGET_PROPERTY:${module},INCLUDE_DIRECTORIES>")
  set(_nonempty_includes "$<FILTER:${_raw_includes},EXCLUDE,^$>")
  set(_clean_includes "$<REMOVE_DUPLICATES:${_nonempty_includes}>")
  set(_inc_join "$<JOIN:${_clean_includes},$<SEMICOLON>-I>")
  set(_inc_genex "$<$<BOOL:${_clean_includes}>:-I${_inc_join}>")
  set(_api_prop "$<TARGET_PROPERTY:${module},SIMICS_API>")
  set(_api_genex "$<$<BOOL:${_api_prop}>:--simics-api=${_api_prop}>")
  set(_mod_dmlc_flags "$<TARGET_PROPERTY:${module},SIMICS_DMLC_FLAGS>")

  set(_format_commands "")
  set(_check_commands "")
  list(LENGTH _resolved_dml_files _num_files)
  math(EXPR _last_idx "${_num_files} - 1")

  foreach(_idx RANGE 0 ${_last_idx})
    list(GET _resolved_orig_cands ${_idx} _orig_cand)
    list(GET _resolved_dml_files ${_idx} _dml_real)
    get_source_file_property(_src_flags "${_orig_cand}"
      DIRECTORY "${_source_dir}"
      SIMICS_DMLC_FLAGS
    )
    if(NOT _src_flags)
      set(_src_flags "")
    endif()

    list(APPEND _format_commands
      COMMAND "${DMLFMT_EXECUTABLE}"
        ${_dmlfmt_flags}
        --device "${_dml_real}"
        --
        "${_api_genex}"
        "${_mod_dmlc_flags}"
        ${_src_flags}
        ${ARG_EXTRA_DMLC_FLAGS}
        "${_inc_genex}"
    )

    if(NOT ARG_NO_CHECK_TARGET)
      list(APPEND _check_commands
        COMMAND "${DMLFMT_EXECUTABLE}"
          ${_dmlfmt_flags}
          --check
          --device "${_dml_real}"
          --
          "${_api_genex}"
          "${_mod_dmlc_flags}"
          ${_src_flags}
          ${ARG_EXTRA_DMLC_FLAGS}
          "${_inc_genex}"
      )
    endif()
  endforeach()

  add_custom_target("${_target_name}"
    ${_format_commands}
    WORKING_DIRECTORY "${_source_dir}"
    COMMENT "Formatting DML files for Simics module ${module}"
    COMMAND_EXPAND_LISTS
    VERBATIM
    USES_TERMINAL
  )

  if(NOT ARG_NO_CHECK_TARGET)
    add_custom_target("${_check_target_name}"
      ${_check_commands}
      WORKING_DIRECTORY "${_source_dir}"
      COMMENT "Checking DML formatting for Simics module ${module}"
      COMMAND_EXPAND_LISTS
      VERBATIM
      USES_TERMINAL
    )
  endif()

  if(NOT ARG_TARGET_NAME)
    set_property(GLOBAL APPEND PROPERTY _DMLFMT_REGISTERED_MODULES "${module}")
  endif()

  if(NOT ARG_NO_AGGREGATE)
    _dmlfmt_ensure_aggregate_targets()
    if(DMLFMT_ALL_TARGET AND TARGET "${DMLFMT_ALL_TARGET}")
      add_dependencies("${DMLFMT_ALL_TARGET}" "${_target_name}")
    endif()
    if(NOT ARG_NO_CHECK_TARGET
        AND DMLFMT_CHECK_ALL_TARGET
        AND TARGET "${DMLFMT_CHECK_ALL_TARGET}")
      add_dependencies("${DMLFMT_CHECK_ALL_TARGET}" "${_check_target_name}")
    endif()
  endif()
endfunction()

function(dmlfmt_add_project_targets)
  set(_options
    NO_CHECK_TARGET
    INCLUDE_PACKAGES
    FOLLOW_ALL_IMPORT
    NO_DEFAULT_SIMICS_EXCLUDE
  )
  set(_one_value_args
    PREFIX
    CHECK_PREFIX
    SOURCE_ROOT
    LINE_LENGTH
    INCLUDE_EXTERNAL
    EXCLUDE
    EXTEND_EXCLUDE
    FORCE_EXCLUDE
  )
  set(_multi_value_args
    EXCLUDE_MODULES
    EXTRA_FLAGS
    EXTRA_DMLC_FLAGS
  )
  _dmlfmt_parse_args(0 "${ARGC}" ARG
    "${_options}" "${_one_value_args}" "${_multi_value_args}"
  )

  if(ARG_UNPARSED_ARGUMENTS)
    string(REPLACE ";" " " _unparsed "${ARG_UNPARSED_ARGUMENTS}")
    message(FATAL_ERROR
      "dmlfmt_add_project_targets: unexpected arguments: ${_unparsed}"
    )
  endif()

  if(ARG_KEYWORDS_MISSING_VALUES)
    string(REPLACE ";" " " _missing "${ARG_KEYWORDS_MISSING_VALUES}")
    message(FATAL_ERROR
      "dmlfmt_add_project_targets: missing values for: ${_missing}"
    )
  endif()

  get_property(_idx GLOBAL PROPERTY _DMLFMT_DEFERRED_COUNT)
  if(NOT _idx)
    set(_idx 0)
  endif()
  math(EXPR _next_idx "${_idx} + 1")
  set_property(GLOBAL PROPERTY _DMLFMT_DEFERRED_COUNT "${_next_idx}")

  foreach(_opt IN LISTS _options)
    set_property(GLOBAL PROPERTY "_DMLFMT_DEFERRED_${_idx}_${_opt}"
      "${ARG_${_opt}}"
    )
  endforeach()

  foreach(_key IN LISTS _one_value_args _multi_value_args)
    if(DEFINED "ARG_${_key}")
      set_property(GLOBAL PROPERTY "_DMLFMT_DEFERRED_${_idx}_HAS_${_key}" TRUE)
      set_property(GLOBAL PROPERTY "_DMLFMT_DEFERRED_${_idx}_${_key}"
        "${ARG_${_key}}"
      )
    else()
      set_property(GLOBAL PROPERTY "_DMLFMT_DEFERRED_${_idx}_HAS_${_key}"
        FALSE
      )
      set_property(GLOBAL PROPERTY "_DMLFMT_DEFERRED_${_idx}_${_key}" "")
    endif()
  endforeach()

  cmake_language(EVAL CODE "
    cmake_language(DEFER DIRECTORY \"\${CMAKE_SOURCE_DIR}\"
      CALL _dmlfmt_add_project_targets_deferred \"${_idx}\"
    )
  ")
endfunction()

function(_dmlfmt_add_project_targets_deferred call_idx)
  _dmlfmt_check_executable(_have_dmlfmt)
  if(NOT _have_dmlfmt)
    return()
  endif()

  _dmlfmt_ensure_aggregate_targets()

  get_property(_all_dml_modules GLOBAL PROPERTY SIMICS_DML_MODULES)
  if(NOT _all_dml_modules)
    return()
  endif()
  list(REMOVE_DUPLICATES _all_dml_modules)
  list(SORT _all_dml_modules)

  get_property(_registered_modules GLOBAL PROPERTY _DMLFMT_REGISTERED_MODULES)
  if(NOT _registered_modules)
    set(_registered_modules "")
  endif()

  foreach(_opt IN ITEMS
      NO_CHECK_TARGET INCLUDE_PACKAGES FOLLOW_ALL_IMPORT
      NO_DEFAULT_SIMICS_EXCLUDE)
    get_property(_opt_${_opt} GLOBAL PROPERTY
      "_DMLFMT_DEFERRED_${call_idx}_${_opt}"
    )
  endforeach()

  foreach(_key IN ITEMS
      PREFIX CHECK_PREFIX SOURCE_ROOT LINE_LENGTH INCLUDE_EXTERNAL
      EXCLUDE EXTEND_EXCLUDE FORCE_EXCLUDE
      EXCLUDE_MODULES EXTRA_FLAGS EXTRA_DMLC_FLAGS)
    get_property(_has_${_key} GLOBAL PROPERTY
      "_DMLFMT_DEFERRED_${call_idx}_HAS_${_key}"
    )
    get_property(_val_${_key} GLOBAL PROPERTY
      "_DMLFMT_DEFERRED_${call_idx}_${_key}"
    )
  endforeach()

  if(_has_SOURCE_ROOT AND _val_SOURCE_ROOT)
    cmake_path(NORMAL_PATH _val_SOURCE_ROOT OUTPUT_VARIABLE _source_root)
  else()
    cmake_path(NORMAL_PATH CMAKE_SOURCE_DIR OUTPUT_VARIABLE _source_root)
  endif()

  if(_has_PREFIX)
    set(_prefix "${_val_PREFIX}")
  else()
    set(_prefix "dmlfmt-")
  endif()

  if(_has_CHECK_PREFIX)
    set(_check_prefix "${_val_CHECK_PREFIX}")
  else()
    set(_check_prefix "dmlfmt-check-")
  endif()

  set(_forwarded_args "")
  if(_opt_NO_CHECK_TARGET)
    list(APPEND _forwarded_args NO_CHECK_TARGET)
  endif()
  if(_opt_FOLLOW_ALL_IMPORT)
    list(APPEND _forwarded_args FOLLOW_ALL_IMPORT)
  endif()
  if(_opt_NO_DEFAULT_SIMICS_EXCLUDE)
    list(APPEND _forwarded_args NO_DEFAULT_SIMICS_EXCLUDE)
  endif()
  if(_has_LINE_LENGTH AND _val_LINE_LENGTH)
    list(APPEND _forwarded_args LINE_LENGTH "${_val_LINE_LENGTH}")
  endif()
  if(_has_INCLUDE_EXTERNAL AND _val_INCLUDE_EXTERNAL)
    list(APPEND _forwarded_args INCLUDE_EXTERNAL "${_val_INCLUDE_EXTERNAL}")
  endif()
  if(_has_EXTEND_EXCLUDE AND _val_EXTEND_EXCLUDE)
    list(APPEND _forwarded_args EXTEND_EXCLUDE "${_val_EXTEND_EXCLUDE}")
  endif()
  if(_has_FORCE_EXCLUDE AND _val_FORCE_EXCLUDE)
    list(APPEND _forwarded_args FORCE_EXCLUDE "${_val_FORCE_EXCLUDE}")
  endif()
  if(_has_EXTRA_FLAGS AND _val_EXTRA_FLAGS)
    list(APPEND _forwarded_args EXTRA_FLAGS ${_val_EXTRA_FLAGS})
  endif()
  if(_has_EXTRA_DMLC_FLAGS AND _val_EXTRA_DMLC_FLAGS)
    list(APPEND _forwarded_args EXTRA_DMLC_FLAGS ${_val_EXTRA_DMLC_FLAGS})
  endif()

  foreach(_mod IN LISTS _all_dml_modules)
    if(_has_EXCLUDE_MODULES AND _val_EXCLUDE_MODULES
        AND _mod IN_LIST _val_EXCLUDE_MODULES)
      continue()
    endif()
    if(_mod IN_LIST _registered_modules)
      continue()
    endif()

    get_target_property(_mod_source_dir "${_mod}" SOURCE_DIR)
    if(NOT _mod_source_dir)
      continue()
    endif()

    if(NOT _opt_INCLUDE_PACKAGES)
      cmake_path(IS_PREFIX _source_root "${_mod_source_dir}" NORMALIZE _in_root)
      if(NOT _in_root)
        continue()
      endif()
      _dmlfmt_is_package_dir("${_mod_source_dir}" _is_pkg)
      if(_is_pkg)
        continue()
      endif()
    endif()

    if(_has_EXCLUDE)
      dmlfmt_add_target("${_mod}"
        PREFIX "${_prefix}"
        CHECK_PREFIX "${_check_prefix}"
        EXCLUDE "${_val_EXCLUDE}"
        ${_forwarded_args}
      )
    else()
      dmlfmt_add_target("${_mod}"
        PREFIX "${_prefix}"
        CHECK_PREFIX "${_check_prefix}"
        ${_forwarded_args}
      )
    endif()
  endforeach()
endfunction()
