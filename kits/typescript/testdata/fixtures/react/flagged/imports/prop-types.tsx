import PropTypes from "prop-types";

export function Title({ text }: { text: string }) {
  return <h1>{text}</h1>;
}

Title.propTypes = { text: PropTypes.string };
